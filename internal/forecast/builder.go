// Package forecast assembles 168 hourly surf scores from the latest ingested
// wind, swell, and tide data. It joins those sources on a UTC hourly grid,
// runs the pure scoring function at each hour, and persists the result.
package forecast

import (
	"context"
	"fmt"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/clock"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
	"github.com/joeltcook93/ftp-surf/internal/tide"
)

const metersToFeet = 3.28084
const msToKnots = 1.94384

const HorizonHours = 168

type Config struct {
	BuoyStation string
	// BarState is the currently-believed sandbar state. Set from `sessions` later.
	BarState scoring.BarKind
}

type Series struct {
	ComputedAt    time.Time
	CoeffsVersion string
	Hours         []store.ForecastHour
}

// Build computes a fresh 7-day forecast and writes it to forecast_hourly.
func Build(ctx context.Context, db *store.DB, cfg Config) (Series, error) {
	coeffs, err := db.ActiveCoefficients(ctx)
	if err != nil {
		return Series{}, fmt.Errorf("load coefficients: %w", err)
	}

	cfg.BarState = resolveBarState(ctx, db, cfg.BarState)

	nowHour := clock.FloorHour(time.Now().UTC())
	// Back-start from local midnight today so the day card can render past hours
	// (9am/12pm/3pm) with the same score pipeline as future hours. Forward
	// horizon stays at nowHour + HorizonHours so best-window detection is
	// unchanged.
	start := clock.StartOfLocalDay(nowHour)
	if start.After(nowHour) {
		start = nowHour
	}
	horizonEnd := nowHour.Add(HorizonHours * time.Hour)
	totalHours := int(horizonEnd.Sub(start) / time.Hour)

	windRun, err := db.LatestRunAt(ctx, "wind_forecast")
	if err != nil {
		return Series{}, fmt.Errorf("latest wind run: %w", err)
	}
	marineRun, err := db.LatestRunAt(ctx, "marine_forecast")
	if err != nil {
		return Series{}, fmt.Errorf("latest marine run: %w", err)
	}

	windRows, err := db.WindForecastBetween(ctx, windRun, start.Unix(), horizonEnd.Unix())
	if err != nil {
		return Series{}, fmt.Errorf("wind rows: %w", err)
	}
	marineRows, err := db.MarineForecastBetween(ctx, marineRun, start.Unix(), horizonEnd.Unix())
	if err != nil {
		return Series{}, fmt.Errorf("marine rows: %w", err)
	}
	// 12 hours buffer so we always have bracketing extremes for the boundary hours.
	tideBuffer := int64(12 * 3600)
	tideExtremes, err := db.TideExtremesBetween(ctx, start.Unix(), horizonEnd.Unix(), tideBuffer)
	if err != nil {
		return Series{}, fmt.Errorf("tide extremes: %w", err)
	}
	buoy, err := db.LatestBuoyObservation(ctx, cfg.BuoyStation)
	if err != nil {
		return Series{}, fmt.Errorf("latest buoy: %w", err)
	}

	windByHour := indexWind(windRows)
	marineByHour := indexMarine(marineRows)

	series := Series{
		ComputedAt:    time.Now().UTC(),
		CoeffsVersion: coeffs.Version,
		Hours:         make([]store.ForecastHour, 0, totalHours),
	}
	for h := 0; h < totalHours; h++ {
		t := start.Add(time.Duration(h) * time.Hour)
		in := buildInputs(t, windByHour[t.Unix()], marineByHour[t.Unix()], tideExtremes, buoy, cfg)
		score := scoring.Compute(in, coeffs)

		series.Hours = append(series.Hours, store.ForecastHour{
			Ts:            t,
			ComputedAt:    series.ComputedAt,
			CoeffsVersion: coeffs.Version,
			Score:         score.Final,
			Generic:       score.Generic,
			Base:          score.Factors.Base,
			Jetty:         score.Factors.Jetty,
			Tide:          score.Factors.Tide,
			Wind:          score.Factors.Wind,
			Shadow:        score.Factors.Shadow,
			Bar:           score.Factors.Bar,
			WindKt:        in.WindSpeedKt,
			WindDir:       in.WindDirDeg,
			TideFt:        in.TideFt,
			SwellHFt:      in.PrimarySwellHFt,
			SwellPS:       in.PrimarySwellPS,
			SwellDirDeg:   in.PrimarySwellDirDeg,
			Reasoning:     score.Reasoning,
		})
	}

	if err := db.WriteForecastSeries(ctx, series.Hours); err != nil {
		return Series{}, fmt.Errorf("write series: %w", err)
	}
	return series, nil
}

// SnapshotAt builds a scoring snapshot for a single timestamp using whatever
// wind/marine/tide/buoy data is already in the database. Used by session
// logging to reconstruct conditions at a time outside the live forecast
// horizon (e.g., this morning, when the horizon currently starts at noon).
//
// Returns the Inputs + Score under the currently-active coefficients. The
// caller owns persistence — this is a pure read.
func SnapshotAt(ctx context.Context, db *store.DB, cfg Config, t time.Time) (scoring.Inputs, scoring.Score, error) {
	coeffs, err := db.ActiveCoefficients(ctx)
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("active coeffs: %w", err)
	}
	cfg.BarState = resolveBarState(ctx, db, cfg.BarState)
	hour := clock.FloorHour(t)

	windRun, err := db.LatestRunAt(ctx, "wind_forecast")
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("wind run: %w", err)
	}
	marineRun, err := db.LatestRunAt(ctx, "marine_forecast")
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("marine run: %w", err)
	}

	windRows, err := db.WindForecastBetween(ctx, windRun, hour.Unix(), hour.Unix())
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("wind rows: %w", err)
	}
	marineRows, err := db.MarineForecastBetween(ctx, marineRun, hour.Unix(), hour.Unix())
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("marine rows: %w", err)
	}
	tideExtremes, err := db.TideExtremesBetween(ctx, hour.Unix(), hour.Unix(), 12*3600)
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("tide: %w", err)
	}
	buoy, err := db.LatestBuoyObservation(ctx, cfg.BuoyStation)
	if err != nil {
		return scoring.Inputs{}, scoring.Score{}, fmt.Errorf("buoy: %w", err)
	}

	var wind store.WindRow
	if len(windRows) > 0 {
		wind = windRows[0]
	}
	var marine store.MarineRow
	if len(marineRows) > 0 {
		marine = marineRows[0]
	}

	in := buildInputs(hour, wind, marine, tideExtremes, buoy, cfg)
	score := scoring.Compute(in, coeffs)
	return in, score, nil
}

// resolveBarState reads the most recent bar_state_obs row and returns it as a
// scoring.BarKind. Falls back to `fallback` (typically cfg.BarState or
// BarUnknown) when the table is empty or returns an unrecognized state.
//
// The inference pipeline (ehydro/storm/manual) writes rows ordered by
// observed_at, so "freshest event wins" is the natural semantics — a storm
// today beats an eHydro cluster from months ago, and a manual session log
// from the user beats them both until the next event is recorded.
func resolveBarState(ctx context.Context, db *store.DB, fallback scoring.BarKind) scoring.BarKind {
	obs, err := db.LatestBarState(ctx)
	if err != nil {
		return fallback
	}
	switch kind := scoring.BarKind(obs.State); kind {
	case scoring.BarPostBypass, scoring.BarNormal, scoring.BarPreDredge, scoring.BarStormReset:
		return kind
	case scoring.BarUnknown:
		return scoring.BarUnknown
	}
	return fallback
}

func indexWind(rows []store.WindRow) map[int64]store.WindRow {
	m := make(map[int64]store.WindRow, len(rows))
	for _, r := range rows {
		m[r.Ts] = r
	}
	return m
}

func indexMarine(rows []store.MarineRow) map[int64]store.MarineRow {
	m := make(map[int64]store.MarineRow, len(rows))
	for _, r := range rows {
		m[r.Ts] = r
	}
	return m
}

func buildInputs(
	t time.Time,
	wind store.WindRow,
	marine store.MarineRow,
	tideExtremes []tide.Extreme,
	buoy store.BuoyObsLatest,
	cfg Config,
) scoring.Inputs {
	in := scoring.Inputs{At: t, BarState: cfg.BarState}
	if in.BarState == "" {
		in.BarState = scoring.BarUnknown
	}

	// Primary swell — prefer Open-Meteo marine forecast; fall back to buoy spec.
	if marine.SwellHFt.Valid && marine.SwellPS.Valid && marine.SwellDirDeg.Valid {
		in.PrimarySwellHFt = marine.SwellHFt.Float64
		in.PrimarySwellPS = marine.SwellPS.Float64
		in.PrimarySwellDirDeg = marine.SwellDirDeg.Float64
	} else if buoy.SwellHM.Valid && buoy.SwellPS.Valid && buoy.SwellDirDeg.Valid {
		in.PrimarySwellHFt = buoy.SwellHM.Float64 * metersToFeet
		in.PrimarySwellPS = buoy.SwellPS.Float64
		in.PrimarySwellDirDeg = buoy.SwellDirDeg.Float64
	}

	// Secondary swell (wind sea) — Open-Meteo's wind_wave_*, else buoy wsea_*.
	if marine.WseaHFt.Valid && marine.WseaPS.Valid && marine.WseaDirDeg.Valid {
		in.SecondarySwellHFt = marine.WseaHFt.Float64
		in.SecondarySwellPS = marine.WseaPS.Float64
		in.SecondarySwellDirDeg = marine.WseaDirDeg.Float64
	} else if buoy.WseaHM.Valid && buoy.WseaPS.Valid && buoy.WseaDirDeg.Valid {
		in.SecondarySwellHFt = buoy.WseaHM.Float64 * metersToFeet
		in.SecondarySwellPS = buoy.WseaPS.Float64
		in.SecondarySwellDirDeg = buoy.WseaDirDeg.Float64
	}

	// Wind — Open-Meteo forecast preferred; fall back to latest buoy obs.
	switch {
	case wind.WspdKt.Valid && wind.WdirDeg.Valid:
		in.WindSpeedKt = wind.WspdKt.Float64
		in.WindDirDeg = wind.WdirDeg.Float64
		if wind.GstKt.Valid {
			in.WindGustKt = wind.GstKt.Float64
		}
	case buoy.WspdMS.Valid && buoy.WdirDeg.Valid:
		in.WindSpeedKt = buoy.WspdMS.Float64 * msToKnots
		in.WindDirDeg = buoy.WdirDeg.Float64
		if buoy.GstMS.Valid {
			in.WindGustKt = buoy.GstMS.Float64 * msToKnots
		}
	}

	// Tide — cosine interpolation between adjacent H/L.
	if level, trend, ok := tide.Interpolate(t, tideExtremes); ok {
		in.TideFt = level
		switch trend {
		case tide.TrendRising:
			in.TideTrend = scoring.TrendRising
		case tide.TrendFalling:
			in.TideTrend = scoring.TrendFalling
		default:
			in.TideTrend = scoring.TrendSlack
		}
	} else {
		in.TideTrend = scoring.TrendSlack
	}

	return in
}

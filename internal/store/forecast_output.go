package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/scoring"
)

type ForecastHour struct {
	Ts            time.Time
	ComputedAt    time.Time
	CoeffsVersion string
	Score         int
	Generic       int
	Base          float64
	Jetty         float64
	Tide          float64
	Wind          float64
	Shadow        float64
	Bar           float64
	WindKt        float64
	WindDir       float64
	TideFt        float64
	SwellHFt      float64
	SwellPS       float64
	SwellDirDeg   float64
	Reasoning     []string
}

// UpsertForecastHourly replaces any existing row for the same ts PK.
func (db *DB) UpsertForecastHourly(ctx context.Context, tx Execer, h ForecastHour) error {
	reasoningJSON, err := json.Marshal(h.Reasoning)
	if err != nil {
		return err
	}
	ex := tx
	if ex == nil {
		ex = db.Write
	}
	_, err = ex.ExecContext(ctx, `
INSERT INTO forecast_hourly
  (ts, computed_at, coeffs_version, score, generic,
   base, jetty, tide, wind, shadow, bar,
   wind_kt, wind_dir, tide_ft,
   swell_h_ft, swell_p_s, swell_dir_deg, reasoning_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(ts) DO UPDATE SET
  computed_at     = excluded.computed_at,
  coeffs_version  = excluded.coeffs_version,
  score           = excluded.score,
  generic         = excluded.generic,
  base            = excluded.base,
  jetty           = excluded.jetty,
  tide            = excluded.tide,
  wind            = excluded.wind,
  shadow          = excluded.shadow,
  bar             = excluded.bar,
  wind_kt         = excluded.wind_kt,
  wind_dir        = excluded.wind_dir,
  tide_ft         = excluded.tide_ft,
  swell_h_ft      = excluded.swell_h_ft,
  swell_p_s       = excluded.swell_p_s,
  swell_dir_deg   = excluded.swell_dir_deg,
  reasoning_json  = excluded.reasoning_json
`,
		h.Ts.Unix(), h.ComputedAt.Unix(), h.CoeffsVersion, h.Score, h.Generic,
		h.Base, h.Jetty, h.Tide, h.Wind, h.Shadow, h.Bar,
		h.WindKt, h.WindDir, h.TideFt, h.SwellHFt, h.SwellPS, h.SwellDirDeg,
		string(reasoningJSON))
	return err
}

func (db *DB) ForecastHourlyBetween(ctx context.Context, startTs, endTs int64) ([]ForecastHour, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT ts, computed_at, coeffs_version, score, generic,
       base, jetty, tide, wind, shadow, bar,
       wind_kt, wind_dir, tide_ft,
       swell_h_ft, swell_p_s, swell_dir_deg, reasoning_json
FROM forecast_hourly WHERE ts >= ? AND ts <= ? ORDER BY ts ASC
`, startTs, endTs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForecastHour
	for rows.Next() {
		var h ForecastHour
		var tsUnix, computedUnix int64
		var reasoningStr string
		if err := rows.Scan(
			&tsUnix, &computedUnix, &h.CoeffsVersion, &h.Score, &h.Generic,
			&h.Base, &h.Jetty, &h.Tide, &h.Wind, &h.Shadow, &h.Bar,
			&h.WindKt, &h.WindDir, &h.TideFt,
			&h.SwellHFt, &h.SwellPS, &h.SwellDirDeg, &reasoningStr); err != nil {
			return nil, err
		}
		h.Ts = unixToTime(tsUnix)
		h.ComputedAt = unixToTime(computedUnix)
		if reasoningStr != "" {
			_ = json.Unmarshal([]byte(reasoningStr), &h.Reasoning)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// NearestForecastHour returns the forecast row whose ts is closest to target.
// Searches within a 2-hour window (target±2h) so stale picks don't leak in.
func (db *DB) NearestForecastHour(ctx context.Context, target time.Time) (ForecastHour, bool, error) {
	window := int64(2 * 3600)
	t := target.Unix()
	row := db.Read.QueryRowContext(ctx, `
SELECT ts, computed_at, coeffs_version, score, generic,
       base, jetty, tide, wind, shadow, bar,
       wind_kt, wind_dir, tide_ft,
       swell_h_ft, swell_p_s, swell_dir_deg, reasoning_json
FROM forecast_hourly
WHERE ts >= ? AND ts <= ?
ORDER BY ABS(ts - ?) ASC LIMIT 1
`, t-window, t+window, t)
	var h ForecastHour
	var tsUnix, computedUnix int64
	var reasoningStr string
	if err := row.Scan(
		&tsUnix, &computedUnix, &h.CoeffsVersion, &h.Score, &h.Generic,
		&h.Base, &h.Jetty, &h.Tide, &h.Wind, &h.Shadow, &h.Bar,
		&h.WindKt, &h.WindDir, &h.TideFt,
		&h.SwellHFt, &h.SwellPS, &h.SwellDirDeg, &reasoningStr,
	); err != nil {
		if err == sql.ErrNoRows {
			return ForecastHour{}, false, nil
		}
		return ForecastHour{}, false, err
	}
	h.Ts = unixToTime(tsUnix)
	h.ComputedAt = unixToTime(computedUnix)
	if reasoningStr != "" {
		_ = json.Unmarshal([]byte(reasoningStr), &h.Reasoning)
	}
	return h, true, nil
}

// WriteForecastSeries batches an entire series into a single transaction.
func (db *DB) WriteForecastSeries(ctx context.Context, hours []ForecastHour) error {
	tx, err := db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, h := range hours {
		if err := db.UpsertForecastHourly(ctx, tx, h); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// Score summary used for pulling canonical score objects out of the table.
var _ = scoring.DefaultV1

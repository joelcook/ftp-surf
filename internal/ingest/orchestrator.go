package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/ingest/coops"
	"github.com/joeltcook93/ftp-surf/internal/ingest/ehydro"
	"github.com/joeltcook93/ftp-surf/internal/ingest/ndbc"
	"github.com/joeltcook93/ftp-surf/internal/ingest/nws"
	"github.com/joeltcook93/ftp-surf/internal/ingest/openmeteo"
	"github.com/joeltcook93/ftp-surf/internal/ingest/surfline"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

type Config struct {
	BuoyStation       string  // e.g. "41114"
	TideStation       string  // e.g. "8722670"
	TideDatum         string  // "MLLW"
	WindLat           float64 // ~27.48
	WindLon           float64 // ~-80.31
	MarineLat         float64 // offshore point
	MarineLon         float64
	SurflineSpot      string  // Surfline spotId; empty disables Surfline ingest
	SurflineToken     string  // Surfline accesstoken
	EHydroDistrict    string  // USACE district code, e.g. "CESAJ" (Jacksonville)
	EHydroFeatureLike string  // SQL LIKE pattern, e.g. "%FORT PIERCE%"
	NWSLat            float64 // lightning overlay point; 0,0 disables
	NWSLon            float64
	HTTPClient        *http.Client
}

type Orchestrator struct {
	cfg Config
	db  *store.DB
}

func New(db *store.DB, cfg Config) *Orchestrator {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Orchestrator{cfg: cfg, db: db}
}

// RunCycle fetches all four sources sequentially. Errors on any one source are
// recorded in ingest_health but do not abort the cycle.
func (o *Orchestrator) RunCycle(ctx context.Context) error {
	now := time.Now().UTC()
	fetchedAt := now.Unix()

	if err := o.ingestNDBC(ctx, fetchedAt); err != nil {
		o.recordErr(ctx, "ndbc", now, err)
	} else {
		o.recordOK(ctx, "ndbc", now)
	}

	if err := o.ingestCOOPS(ctx, fetchedAt); err != nil {
		o.recordErr(ctx, "coops", now, err)
	} else {
		o.recordOK(ctx, "coops", now)
	}

	if err := o.ingestWind(ctx, fetchedAt); err != nil {
		o.recordErr(ctx, "openmeteo_wind", now, err)
	} else {
		o.recordOK(ctx, "openmeteo_wind", now)
	}

	if err := o.ingestMarine(ctx, fetchedAt); err != nil {
		o.recordErr(ctx, "openmeteo_marine", now, err)
	} else {
		o.recordOK(ctx, "openmeteo_marine", now)
	}

	if o.cfg.SurflineSpot != "" && o.cfg.SurflineToken != "" {
		if err := o.ingestSurfline(ctx, fetchedAt); err != nil {
			o.recordErr(ctx, "surfline", now, err)
		} else {
			o.recordOK(ctx, "surfline", now)
		}
	}

	if o.cfg.NWSLat != 0 || o.cfg.NWSLon != 0 {
		if err := o.ingestNWS(ctx, now, fetchedAt); err != nil {
			o.recordErr(ctx, "nws", now, err)
		} else {
			o.recordOK(ctx, "nws", now)
		}
	}

	// Storm-reset check runs every cycle (cheap). It reads recent NDBC rows
	// we just ingested; fires a bar_state_obs row if today's Hs history
	// qualifies as a reset event.
	if err := o.checkStormReset(ctx, now); err != nil {
		log.Printf("storm-reset check: %v", err)
	}

	return nil
}

// RunEHydroCycle fetches USACE survey metadata and updates bar_state_obs. It's
// a separate entrypoint from RunCycle because eHydro updates weekly at most —
// a 24h ticker is plenty. Safe to call concurrently with RunCycle.
func (o *Orchestrator) RunEHydroCycle(ctx context.Context) error {
	if o.cfg.EHydroFeatureLike == "" {
		return nil
	}
	now := time.Now().UTC()
	if err := o.ingestEHydro(ctx, now); err != nil {
		o.recordErr(ctx, "ehydro", now, err)
		return err
	}
	o.recordOK(ctx, "ehydro", now)
	return nil
}

func (o *Orchestrator) ingestNDBC(ctx context.Context, fetchedAt int64) error {
	realtime, err := ndbc.FetchRealtime(ctx, o.cfg.HTTPClient, o.cfg.BuoyStation)
	if err != nil {
		return fmt.Errorf("ndbc realtime: %w", err)
	}
	for _, rec := range realtime {
		if err := o.db.UpsertBuoyRealtime(ctx, rec, fetchedAt); err != nil {
			return fmt.Errorf("ndbc realtime upsert: %w", err)
		}
	}
	spec, err := ndbc.FetchSpec(ctx, o.cfg.HTTPClient, o.cfg.BuoyStation)
	if err != nil {
		return fmt.Errorf("ndbc spec: %w", err)
	}
	for _, rec := range spec {
		if err := o.db.UpsertBuoySpec(ctx, rec, fetchedAt); err != nil {
			return fmt.Errorf("ndbc spec upsert: %w", err)
		}
	}
	return nil
}

func (o *Orchestrator) ingestCOOPS(ctx context.Context, fetchedAt int64) error {
	preds, err := coops.FetchHiLoPredictions(ctx, o.cfg.HTTPClient, o.cfg.TideStation, o.cfg.TideDatum)
	if err != nil {
		return err
	}
	for _, p := range preds {
		if err := o.db.UpsertTidePrediction(ctx, p, fetchedAt); err != nil {
			return fmt.Errorf("coops upsert: %w", err)
		}
	}
	return nil
}

func (o *Orchestrator) ingestWind(ctx context.Context, runAt int64) error {
	recs, err := openmeteo.FetchWindForecast(ctx, o.cfg.HTTPClient, o.cfg.WindLat, o.cfg.WindLon)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if err := o.db.UpsertWindForecast(ctx, runAt, r); err != nil {
			return fmt.Errorf("wind upsert: %w", err)
		}
	}
	return nil
}

func (o *Orchestrator) ingestMarine(ctx context.Context, runAt int64) error {
	recs, err := openmeteo.FetchMarineForecast(ctx, o.cfg.HTTPClient, o.cfg.MarineLat, o.cfg.MarineLon)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if err := o.db.UpsertMarineForecast(ctx, runAt, r); err != nil {
			return fmt.Errorf("marine upsert: %w", err)
		}
	}
	return nil
}

func (o *Orchestrator) ingestSurfline(ctx context.Context, fetchedAt int64) error {
	c := &surfline.Client{
		HTTP:   o.cfg.HTTPClient,
		Token:  o.cfg.SurflineToken,
		SpotID: o.cfg.SurflineSpot,
		Days:   7,
	}
	ratingRun, ratings, err := c.FetchRating(ctx)
	if err != nil {
		return fmt.Errorf("rating fetch: %w", err)
	}
	for _, r := range ratings {
		if err := o.db.UpsertSurflineRating(ctx, o.cfg.SurflineSpot, ratingRun.InitializedAt.Unix(), r, fetchedAt); err != nil {
			return fmt.Errorf("rating upsert: %w", err)
		}
	}
	surfRun, surfs, err := c.FetchSurf(ctx)
	if err != nil {
		return fmt.Errorf("surf fetch: %w", err)
	}
	for _, s := range surfs {
		if err := o.db.UpsertSurflineSurf(ctx, o.cfg.SurflineSpot, surfRun.InitializedAt.Unix(), s, fetchedAt); err != nil {
			return fmt.Errorf("surf upsert: %w", err)
		}
	}
	return nil
}

// ingestNWS fetches the active alerts near our point, keeps the ones that
// indicate convective risk, and upserts them. Pruning rows older than a
// day is a cheap keep-alive so the nws_alerts table stays small.
func (o *Orchestrator) ingestNWS(ctx context.Context, now time.Time, fetchedAt int64) error {
	c := &nws.Client{
		HTTPClient: o.cfg.HTTPClient,
		Lat:        o.cfg.NWSLat,
		Lon:        o.cfg.NWSLon,
	}
	alerts, err := c.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("nws fetch: %w", err)
	}
	for _, a := range alerts {
		if err := o.db.UpsertNWSAlert(ctx, a, fetchedAt); err != nil {
			return fmt.Errorf("nws upsert: %w", err)
		}
	}
	_ = o.db.PruneExpiredNWSAlerts(ctx, now.Add(-24*time.Hour))
	return nil
}

// ingestEHydro: fetch surveys → upsert all rows → reclassify bar state → only
// insert a new bar_state_obs when the classification differs from the latest
// ehydro-source row (avoids noisy duplicates every 24h).
func (o *Orchestrator) ingestEHydro(ctx context.Context, now time.Time) error {
	c := &ehydro.Client{
		HTTPClient:      o.cfg.HTTPClient,
		DistrictCode:    o.cfg.EHydroDistrict,
		FeatureNameLike: o.cfg.EHydroFeatureLike,
	}
	recs, err := c.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("ehydro fetch: %w", err)
	}
	fetchedAt := now.Unix()
	for _, r := range recs {
		if err := o.db.UpsertEHydroSurvey(ctx, r, fetchedAt); err != nil {
			return fmt.Errorf("ehydro upsert: %w", err)
		}
	}
	cls := ehydro.Classify(recs, now)
	// Only emit bar_state_obs if this differs from the last ehydro-sourced row.
	latest, lerr := o.db.LatestBarState(ctx)
	if lerr == nil && latest.Source == "ehydro" && latest.State == cls.State {
		return nil
	}
	if _, err := o.db.InsertBarStateObs(ctx, "ehydro", cls.State, cls.Reason, cls.Evidence, cls.ObservedAt); err != nil {
		return fmt.Errorf("bar_state_obs insert: %w", err)
	}
	return nil
}

// checkStormReset fires a bar_state_obs row when NDBC observations show a
// storm: primary wave height (wvht_m) ≥ 5 ft (1.524 m) sustained for ≥6
// distinct hours within the last 72 hours. File-06 describes this as the
// regime where sand is moved enough to reset bar structure, typically 1–4
// weeks of degraded conditions afterward. We don't try to distinguish
// ground-swell vs wind-swell storms here (0.70-0.90 penalty covers both).
func (o *Orchestrator) checkStormReset(ctx context.Context, now time.Time) error {
	const thresholdM = 1.524 // 5 ft
	const windowSec = 72 * 3600
	const minHours = 6
	count, latestObs, err := o.db.CountBuoyHoursAboveHs(ctx, o.cfg.BuoyStation, thresholdM, windowSec)
	if err != nil {
		return err
	}
	if count < minHours || latestObs.IsZero() {
		return nil
	}

	// Already in storm-reset and the storm is still recent? Skip.
	latest, err := o.db.LatestBarState(ctx)
	if err == nil && latest.State == "storm-reset" && latest.Source == "storm" {
		// If the latest observed_at is within 24h, don't re-emit.
		if now.Sub(latest.ObservedAt) < 24*time.Hour {
			return nil
		}
	}

	evidence, _ := json.Marshal(map[string]any{
		"station":     o.cfg.BuoyStation,
		"hours_over":  count,
		"threshold_m": thresholdM,
		"window_sec":  windowSec,
	})
	reason := fmt.Sprintf("%d hours of Hs ≥ 5 ft on buoy %s in last 72h", count, o.cfg.BuoyStation)
	if _, err := o.db.InsertBarStateObs(ctx, "storm", "storm-reset", reason, string(evidence), latestObs); err != nil {
		return err
	}
	return nil
}

func (o *Orchestrator) recordOK(ctx context.Context, source string, at time.Time) {
	if err := o.db.RecordIngestOK(ctx, source, at); err != nil {
		log.Printf("ingest_health ok record failed for %s: %v", source, err)
	}
}

func (o *Orchestrator) recordErr(ctx context.Context, source string, at time.Time, cause error) {
	log.Printf("ingest %s failed: %v", source, cause)
	if err := o.db.RecordIngestError(ctx, source, at, cause.Error()); err != nil {
		log.Printf("ingest_health error record failed for %s: %v", source, err)
	}
}

package store

import (
	"context"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/ingest/ndbc"
)

func (db *DB) UpsertBuoyRealtime(ctx context.Context, rec ndbc.RealtimeRecord, fetchedAt int64) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO obs_buoy (station, ts, wdir_deg, wspd_ms, gst_ms, wvht_m, dpd_s, apd_s, mwd_deg, wtmp_c, raw_txt, fetched_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(station, ts) DO UPDATE SET
  wdir_deg   = COALESCE(excluded.wdir_deg,   obs_buoy.wdir_deg),
  wspd_ms    = COALESCE(excluded.wspd_ms,    obs_buoy.wspd_ms),
  gst_ms     = COALESCE(excluded.gst_ms,     obs_buoy.gst_ms),
  wvht_m     = COALESCE(excluded.wvht_m,     obs_buoy.wvht_m),
  dpd_s      = COALESCE(excluded.dpd_s,      obs_buoy.dpd_s),
  apd_s      = COALESCE(excluded.apd_s,      obs_buoy.apd_s),
  mwd_deg    = COALESCE(excluded.mwd_deg,    obs_buoy.mwd_deg),
  wtmp_c     = COALESCE(excluded.wtmp_c,     obs_buoy.wtmp_c),
  raw_txt    = excluded.raw_txt,
  fetched_at = excluded.fetched_at
`,
		rec.Station, rec.Time.Unix(),
		nullF(rec.WdirDeg), nullF(rec.WspdMS), nullF(rec.GstMS),
		nullF(rec.WvhtM), nullF(rec.DpdS), nullF(rec.ApdS), nullF(rec.MwdDeg),
		nullF(rec.WtmpC), nullS(rec.Raw), fetchedAt,
	)
	return err
}

func (db *DB) UpsertBuoySpec(ctx context.Context, rec ndbc.SpecRecord, fetchedAt int64) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO obs_buoy (station, ts, wvht_m, swell_h_m, swell_p_s, swell_dir_deg, wsea_h_m, wsea_p_s, wsea_dir_deg, steepness, raw_spec, fetched_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(station, ts) DO UPDATE SET
  wvht_m        = COALESCE(excluded.wvht_m,        obs_buoy.wvht_m),
  swell_h_m     = COALESCE(excluded.swell_h_m,     obs_buoy.swell_h_m),
  swell_p_s     = COALESCE(excluded.swell_p_s,     obs_buoy.swell_p_s),
  swell_dir_deg = COALESCE(excluded.swell_dir_deg, obs_buoy.swell_dir_deg),
  wsea_h_m      = COALESCE(excluded.wsea_h_m,      obs_buoy.wsea_h_m),
  wsea_p_s      = COALESCE(excluded.wsea_p_s,      obs_buoy.wsea_p_s),
  wsea_dir_deg  = COALESCE(excluded.wsea_dir_deg,  obs_buoy.wsea_dir_deg),
  steepness     = COALESCE(excluded.steepness,     obs_buoy.steepness),
  raw_spec      = excluded.raw_spec,
  fetched_at    = excluded.fetched_at
`,
		rec.Station, rec.Time.Unix(),
		nullF(rec.WvhtM), nullF(rec.SwellHM), nullF(rec.SwellPS), nullF(rec.SwellDirDeg),
		nullF(rec.WseaHM), nullF(rec.WseaPS), nullF(rec.WseaDirDeg),
		nullS(rec.Steepness), nullS(rec.Raw), fetchedAt,
	)
	return err
}

func (db *DB) CountBuoyObs(ctx context.Context) (int, error) {
	var n int
	err := db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM obs_buoy`).Scan(&n)
	return n, err
}

// CountBuoyHoursAboveHs returns the number of distinct hourly buckets in the
// last `windowSec` seconds where primary Hs (wvht_m) exceeded `thresholdM`.
// Used by the storm-reset classifier — "6 hours above 5 ft in the last 72h"
// becomes CountBuoyHoursAboveHs(station, 5*0.3048, 72*3600) ≥ 6.
func (db *DB) CountBuoyHoursAboveHs(ctx context.Context, station string, thresholdM float64, windowSec int64) (int, time.Time, error) {
	cutoff := time.Now().UTC().Unix() - windowSec
	rows, err := db.Read.QueryContext(ctx, `
SELECT DISTINCT ts / 3600 AS hour_bucket, MAX(ts) AS max_ts
FROM obs_buoy
WHERE station = ? AND ts >= ? AND wvht_m IS NOT NULL AND wvht_m >= ?
GROUP BY hour_bucket
ORDER BY hour_bucket DESC
`, station, cutoff, thresholdM)
	if err != nil {
		return 0, time.Time{}, err
	}
	defer rows.Close()
	var count int
	var latest int64
	for rows.Next() {
		var bucket, maxTs int64
		if err := rows.Scan(&bucket, &maxTs); err != nil {
			return 0, time.Time{}, err
		}
		count++
		if maxTs > latest {
			latest = maxTs
		}
	}
	if err := rows.Err(); err != nil {
		return 0, time.Time{}, err
	}
	var latestT time.Time
	if latest > 0 {
		latestT = time.Unix(latest, 0).UTC()
	}
	return count, latestT, nil
}

func nullF(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullS(s string) any {
	if s == "" {
		return nil
	}
	return s
}

package store

import (
	"context"

	"github.com/joeltcook93/ftp-surf/internal/ingest/openmeteo"
)

func (db *DB) UpsertWindForecast(ctx context.Context, runAt int64, rec openmeteo.WindRecord) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO wind_forecast (run_at, ts, wspd_kt, wdir_deg, gst_kt)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(run_at, ts) DO UPDATE SET
  wspd_kt  = excluded.wspd_kt,
  wdir_deg = excluded.wdir_deg,
  gst_kt   = excluded.gst_kt
`, runAt, rec.Time.Unix(), nullF(rec.SpeedKt), nullF(rec.DirDeg), nullF(rec.GustKt))
	return err
}

func (db *DB) UpsertMarineForecast(ctx context.Context, runAt int64, rec openmeteo.MarineRecord) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO marine_forecast (run_at, ts, swell_h_ft, swell_p_s, swell_dir_deg, wsea_h_ft, wsea_p_s, wsea_dir_deg)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(run_at, ts) DO UPDATE SET
  swell_h_ft    = excluded.swell_h_ft,
  swell_p_s     = excluded.swell_p_s,
  swell_dir_deg = excluded.swell_dir_deg,
  wsea_h_ft     = excluded.wsea_h_ft,
  wsea_p_s      = excluded.wsea_p_s,
  wsea_dir_deg  = excluded.wsea_dir_deg
`, runAt, rec.Time.Unix(),
		nullF(rec.SwellHFt), nullF(rec.SwellPS), nullF(rec.SwellDirDeg),
		nullF(rec.WseaHFt), nullF(rec.WseaPS), nullF(rec.WseaDirDeg))
	return err
}

func (db *DB) CountWindForecast(ctx context.Context) (int, error) {
	var n int
	err := db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM wind_forecast`).Scan(&n)
	return n, err
}

func (db *DB) CountMarineForecast(ctx context.Context) (int, error) {
	var n int
	err := db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM marine_forecast`).Scan(&n)
	return n, err
}

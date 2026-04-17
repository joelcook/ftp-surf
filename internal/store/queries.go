package store

import (
	"context"
	"database/sql"

	"github.com/joeltcook93/ftp-surf/internal/tide"
)

type WindRow struct {
	Ts        int64
	WspdKt    sql.NullFloat64
	WdirDeg   sql.NullFloat64
	GstKt     sql.NullFloat64
}

type MarineRow struct {
	Ts          int64
	SwellHFt    sql.NullFloat64
	SwellPS     sql.NullFloat64
	SwellDirDeg sql.NullFloat64
	WseaHFt     sql.NullFloat64
	WseaPS      sql.NullFloat64
	WseaDirDeg  sql.NullFloat64
}

type BuoyObsLatest struct {
	Station     string
	Ts          int64
	WvhtM       sql.NullFloat64
	DpdS        sql.NullFloat64
	MwdDeg      sql.NullFloat64
	SwellHM     sql.NullFloat64
	SwellPS     sql.NullFloat64
	SwellDirDeg sql.NullFloat64
	WseaHM      sql.NullFloat64
	WseaPS      sql.NullFloat64
	WseaDirDeg  sql.NullFloat64
	WspdMS      sql.NullFloat64
	WdirDeg     sql.NullFloat64
	GstMS       sql.NullFloat64
}

// LatestRunAt returns the newest run_at present in the given forecast table.
// Returns 0, nil if the table is empty.
func (db *DB) LatestRunAt(ctx context.Context, table string) (int64, error) {
	switch table {
	case "wind_forecast", "marine_forecast":
	default:
		return 0, sql.ErrNoRows
	}
	var t sql.NullInt64
	err := db.Read.QueryRowContext(ctx, `SELECT MAX(run_at) FROM `+table).Scan(&t)
	if err != nil {
		return 0, err
	}
	if !t.Valid {
		return 0, nil
	}
	return t.Int64, nil
}

func (db *DB) WindForecastBetween(ctx context.Context, runAt, startTs, endTs int64) ([]WindRow, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT ts, wspd_kt, wdir_deg, gst_kt
FROM wind_forecast
WHERE run_at = ? AND ts >= ? AND ts <= ?
ORDER BY ts ASC
`, runAt, startTs, endTs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WindRow
	for rows.Next() {
		var r WindRow
		if err := rows.Scan(&r.Ts, &r.WspdKt, &r.WdirDeg, &r.GstKt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (db *DB) MarineForecastBetween(ctx context.Context, runAt, startTs, endTs int64) ([]MarineRow, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT ts, swell_h_ft, swell_p_s, swell_dir_deg, wsea_h_ft, wsea_p_s, wsea_dir_deg
FROM marine_forecast
WHERE run_at = ? AND ts >= ? AND ts <= ?
ORDER BY ts ASC
`, runAt, startTs, endTs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MarineRow
	for rows.Next() {
		var r MarineRow
		if err := rows.Scan(&r.Ts, &r.SwellHFt, &r.SwellPS, &r.SwellDirDeg,
			&r.WseaHFt, &r.WseaPS, &r.WseaDirDeg); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// TideExtremesBetween returns H/L predictions whose time falls in [startTs-buffer, endTs+buffer],
// sorted ascending. Buffer lets the builder find the extremes bracketing the first/last hour.
func (db *DB) TideExtremesBetween(ctx context.Context, startTs, endTs int64, bufferSecs int64) ([]tide.Extreme, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT ts, kind, level_ft
FROM tide_predictions
WHERE ts >= ? AND ts <= ?
ORDER BY ts ASC
`, startTs-bufferSecs, endTs+bufferSecs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []tide.Extreme
	for rows.Next() {
		var ts int64
		var kind string
		var level float64
		if err := rows.Scan(&ts, &kind, &level); err != nil {
			return nil, err
		}
		out = append(out, tide.Extreme{
			Time:  unixToTime(ts),
			Level: level,
			Kind:  kind,
		})
	}
	return out, rows.Err()
}

func (db *DB) LatestBuoyObservation(ctx context.Context, station string) (BuoyObsLatest, error) {
	var b BuoyObsLatest
	err := db.Read.QueryRowContext(ctx, `
SELECT station, ts, wvht_m, dpd_s, mwd_deg,
       swell_h_m, swell_p_s, swell_dir_deg,
       wsea_h_m, wsea_p_s, wsea_dir_deg,
       wspd_ms, wdir_deg, gst_ms
FROM obs_buoy
WHERE station = ?
ORDER BY ts DESC LIMIT 1
`, station).Scan(
		&b.Station, &b.Ts, &b.WvhtM, &b.DpdS, &b.MwdDeg,
		&b.SwellHM, &b.SwellPS, &b.SwellDirDeg,
		&b.WseaHM, &b.WseaPS, &b.WseaDirDeg,
		&b.WspdMS, &b.WdirDeg, &b.GstMS,
	)
	return b, err
}

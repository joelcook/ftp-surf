package store

import (
	"context"
	"database/sql"

	"github.com/joeltcook93/ftp-surf/internal/ingest/surfline"
)

type SurflineRatingRow struct {
	Ts    int64
	Key   string
	Value float64
}

type SurflineSurfRow struct {
	Ts    int64
	MinFt float64
	MaxFt float64
	Plus  bool
	Human string
}

func (db *DB) UpsertSurflineRating(ctx context.Context, spotID string, runAt int64, rec surfline.RatingRecord, fetchedAt int64) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO surfline_rating (spot_id, run_at, ts, key, value, fetched_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(spot_id, run_at, ts) DO UPDATE SET
  key   = excluded.key,
  value = excluded.value,
  fetched_at = excluded.fetched_at
`, spotID, runAt, rec.Time.Unix(), rec.Key, rec.Value, fetchedAt)
	return err
}

func (db *DB) UpsertSurflineSurf(ctx context.Context, spotID string, runAt int64, rec surfline.SurfRecord, fetchedAt int64) error {
	plus := 0
	if rec.Plus {
		plus = 1
	}
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO surfline_surf (spot_id, run_at, ts, min_ft, max_ft, plus, human, raw_min_ft, raw_max_ft, fetched_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(spot_id, run_at, ts) DO UPDATE SET
  min_ft = excluded.min_ft,
  max_ft = excluded.max_ft,
  plus   = excluded.plus,
  human  = excluded.human,
  raw_min_ft = excluded.raw_min_ft,
  raw_max_ft = excluded.raw_max_ft,
  fetched_at = excluded.fetched_at
`, spotID, runAt, rec.Time.Unix(),
		rec.MinFt, rec.MaxFt, plus, rec.Human,
		nullF(rec.RawMinFt), nullF(rec.RawMaxFt),
		fetchedAt)
	return err
}

// LatestSurflineRun returns the newest run_at in the named surfline table for
// the given spot. 0 if empty.
func (db *DB) LatestSurflineRun(ctx context.Context, table, spotID string) (int64, error) {
	switch table {
	case "surfline_rating", "surfline_surf":
	default:
		return 0, sql.ErrNoRows
	}
	var t sql.NullInt64
	err := db.Read.QueryRowContext(ctx, `SELECT MAX(run_at) FROM `+table+` WHERE spot_id = ?`, spotID).Scan(&t)
	if err != nil {
		return 0, err
	}
	if !t.Valid {
		return 0, nil
	}
	return t.Int64, nil
}

func (db *DB) SurflineRatingBetween(ctx context.Context, spotID string, runAt, startTs, endTs int64) (map[int64]SurflineRatingRow, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT ts, key, value
FROM surfline_rating
WHERE spot_id = ? AND run_at = ? AND ts >= ? AND ts <= ?
ORDER BY ts ASC
`, spotID, runAt, startTs, endTs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]SurflineRatingRow)
	for rows.Next() {
		var r SurflineRatingRow
		if err := rows.Scan(&r.Ts, &r.Key, &r.Value); err != nil {
			return nil, err
		}
		out[r.Ts] = r
	}
	return out, rows.Err()
}

func (db *DB) SurflineSurfBetween(ctx context.Context, spotID string, runAt, startTs, endTs int64) (map[int64]SurflineSurfRow, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT ts, min_ft, max_ft, plus, human
FROM surfline_surf
WHERE spot_id = ? AND run_at = ? AND ts >= ? AND ts <= ?
ORDER BY ts ASC
`, spotID, runAt, startTs, endTs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]SurflineSurfRow)
	for rows.Next() {
		var r SurflineSurfRow
		var plus int
		if err := rows.Scan(&r.Ts, &r.MinFt, &r.MaxFt, &plus, &r.Human); err != nil {
			return nil, err
		}
		r.Plus = plus != 0
		out[r.Ts] = r
	}
	return out, rows.Err()
}


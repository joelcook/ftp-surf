package store

import (
	"context"

	"github.com/joeltcook93/ftp-surf/internal/ingest/coops"
)

func (db *DB) UpsertTidePrediction(ctx context.Context, rec coops.TidePrediction, fetchedAt int64) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO tide_predictions (station, ts, kind, level_ft, datum, fetched_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(station, ts) DO UPDATE SET
  kind       = excluded.kind,
  level_ft   = excluded.level_ft,
  datum      = excluded.datum,
  fetched_at = excluded.fetched_at
`, rec.Station, rec.Time.Unix(), rec.Kind, rec.LevelFt, rec.Datum, fetchedAt)
	return err
}

func (db *DB) CountTidePredictions(ctx context.Context) (int, error) {
	var n int
	err := db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM tide_predictions`).Scan(&n)
	return n, err
}

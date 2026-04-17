package store

import (
	"context"
	"database/sql"
	"time"
)

type SourceHealth struct {
	Source      string
	LastOkAt    time.Time
	LastErrorAt sql.NullTime
	LastError   sql.NullString
}

func (db *DB) RecordIngestOK(ctx context.Context, source string, at time.Time) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO ingest_health (source, last_ok_at) VALUES (?, ?)
ON CONFLICT(source) DO UPDATE SET last_ok_at = excluded.last_ok_at
`, source, at.Unix())
	return err
}

func (db *DB) RecordIngestError(ctx context.Context, source string, at time.Time, msg string) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO ingest_health (source, last_ok_at, last_error_at, last_error)
VALUES (?, 0, ?, ?)
ON CONFLICT(source) DO UPDATE SET last_error_at = excluded.last_error_at, last_error = excluded.last_error
`, source, at.Unix(), msg)
	return err
}

func (db *DB) ListIngestHealth(ctx context.Context) ([]SourceHealth, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT source, last_ok_at, last_error_at, last_error FROM ingest_health ORDER BY source
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceHealth
	for rows.Next() {
		var s SourceHealth
		var okAt int64
		var errAt sql.NullInt64
		if err := rows.Scan(&s.Source, &okAt, &errAt, &s.LastError); err != nil {
			return nil, err
		}
		if okAt > 0 {
			s.LastOkAt = time.Unix(okAt, 0).UTC()
		}
		if errAt.Valid {
			s.LastErrorAt.Valid = true
			s.LastErrorAt.Time = time.Unix(errAt.Int64, 0).UTC()
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

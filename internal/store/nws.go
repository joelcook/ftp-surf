package store

import (
	"context"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/ingest/nws"
)

// UpsertNWSAlert is idempotent on alert ID. NWS alerts are immutable once
// issued, so overwrite on conflict is fine (same values, just refreshed
// fetched_at).
func (db *DB) UpsertNWSAlert(ctx context.Context, a nws.Alert, fetchedAt int64) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO nws_alerts (id, event, severity, headline, onset_unix, expires_unix, fetched_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  event        = excluded.event,
  severity     = excluded.severity,
  headline     = excluded.headline,
  onset_unix   = excluded.onset_unix,
  expires_unix = excluded.expires_unix,
  fetched_at   = excluded.fetched_at
`,
		a.ID, a.Event, a.Severity, a.Headline,
		a.Onset.Unix(), a.Expires.Unix(), fetchedAt,
	)
	return err
}

// ActiveNWSAlerts returns alerts whose [onset, expires] window intersects
// [from, to]. Callers typically pass from=now, to=now+horizon to cover all
// the forecast hours they're about to render.
func (db *DB) ActiveNWSAlerts(ctx context.Context, from, to time.Time) ([]nws.Alert, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT id, event, severity, headline, onset_unix, expires_unix
FROM nws_alerts
WHERE onset_unix < ? AND expires_unix > ?
ORDER BY expires_unix ASC
`, to.Unix(), from.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []nws.Alert
	for rows.Next() {
		var a nws.Alert
		var onset, expires int64
		if err := rows.Scan(&a.ID, &a.Event, &a.Severity, &a.Headline, &onset, &expires); err != nil {
			return nil, err
		}
		a.Onset = time.Unix(onset, 0).UTC()
		a.Expires = time.Unix(expires, 0).UTC()
		out = append(out, a)
	}
	return out, rows.Err()
}

// PruneExpiredNWSAlerts deletes rows whose expires_unix is older than the
// given threshold. Called periodically to keep the table small; no
// functional impact because ActiveNWSAlerts already filters by time.
func (db *DB) PruneExpiredNWSAlerts(ctx context.Context, olderThan time.Time) error {
	_, err := db.Write.ExecContext(ctx, `DELETE FROM nws_alerts WHERE expires_unix < ?`, olderThan.Unix())
	return err
}

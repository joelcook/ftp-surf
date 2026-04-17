package store

import (
	"context"
	"database/sql"
	"time"
)

// PushDevice is one native-push target (iPhone, later Android). Rows are
// upserted by the phone app on launch; failures count drives pruning.
type PushDevice struct {
	ID             int64
	Platform       string // "apns" | "fcm"
	Token          string
	InstallationID string
	CreatedAt      time.Time
	LastOkAt       time.Time
	Failures       int
}

// PushEvent is one bandit decision (notify or quiet) made by the scheduler.
// Ties back to bandit_pulls via PullID for reward attribution.
type PushEvent struct {
	ID         int64
	PullID     int64
	TargetTs   time.Time
	Score      int
	Arm        string
	ContextKey string
	SentAt     time.Time
	Delivered  int
}

// UpsertPushDevice registers or refreshes a device row. The phone app sends
// this on every launch so we always have the freshest token/installation_id.
// Resets failures on a successful re-register.
func (db *DB) UpsertPushDevice(ctx context.Context, platform, token, installationID string) error {
	now := time.Now().UTC().Unix()
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO push_devices (platform, token, installation_id, created_at, last_ok_at, failures)
VALUES (?, ?, ?, ?, NULL, 0)
ON CONFLICT(platform, token) DO UPDATE SET
  installation_id = excluded.installation_id,
  failures        = 0
`, platform, token, installationID, now)
	return err
}

// DeletePushDevice removes a device by platform+token (user turned off
// notifications in iOS settings and the app reported that back).
func (db *DB) DeletePushDevice(ctx context.Context, platform, token string) error {
	_, err := db.Write.ExecContext(ctx,
		`DELETE FROM push_devices WHERE platform = ? AND token = ?`,
		platform, token)
	return err
}

// ListPushDevices returns all devices with failures below the pruning
// threshold (default 5). Callers should retry those; rows with higher
// failures are considered stale and ignored until manually purged.
func (db *DB) ListPushDevices(ctx context.Context, platform string) ([]PushDevice, error) {
	const maxFailures = 5
	var rows *sql.Rows
	var err error
	if platform == "" {
		rows, err = db.Read.QueryContext(ctx, `
SELECT id, platform, token, installation_id, created_at, COALESCE(last_ok_at,0), failures
FROM push_devices
WHERE failures < ?
ORDER BY id`, maxFailures)
	} else {
		rows, err = db.Read.QueryContext(ctx, `
SELECT id, platform, token, installation_id, created_at, COALESCE(last_ok_at,0), failures
FROM push_devices
WHERE platform = ? AND failures < ?
ORDER BY id`, platform, maxFailures)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PushDevice
	for rows.Next() {
		var d PushDevice
		var createdUnix, lastOkUnix int64
		if err := rows.Scan(&d.ID, &d.Platform, &d.Token, &d.InstallationID, &createdUnix, &lastOkUnix, &d.Failures); err != nil {
			return nil, err
		}
		d.CreatedAt = time.Unix(createdUnix, 0).UTC()
		if lastOkUnix > 0 {
			d.LastOkAt = time.Unix(lastOkUnix, 0).UTC()
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// MarkPushDeviceOK resets failures and stamps last_ok_at on a successful send.
func (db *DB) MarkPushDeviceOK(ctx context.Context, id int64) error {
	_, err := db.Write.ExecContext(ctx,
		`UPDATE push_devices SET last_ok_at = ?, failures = 0 WHERE id = ?`,
		time.Now().UTC().Unix(), id)
	return err
}

// MarkPushDeviceFailed increments the failure counter. Rows with failures ≥ 5
// are skipped by ListPushDevices (handled there, not via a delete here — keeps
// history for debugging).
func (db *DB) MarkPushDeviceFailed(ctx context.Context, id int64) error {
	_, err := db.Write.ExecContext(ctx,
		`UPDATE push_devices SET failures = failures + 1 WHERE id = ?`, id)
	return err
}

// InsertPushEvent records a scheduler decision. pullID is the bandit_pulls row
// created by RecordPull — the scheduler always records a pull, even for
// "quiet" decisions, so the quiet arm can accumulate evidence.
func (db *DB) InsertPushEvent(ctx context.Context, pullID int64, targetTs time.Time, score int, arm, contextKey string, delivered int) (int64, error) {
	now := time.Now().UTC().Unix()
	res, err := db.Write.ExecContext(ctx, `
INSERT INTO push_events (pull_id, target_ts, score, arm, context_key, sent_at, delivered)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		pullID, targetTs.Unix(), score, arm, contextKey, now, delivered)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// CountRecentNotifyEvents returns the number of 'notify' push_events in the
// last windowSec seconds. Used by the scheduler's rate limiter.
func (db *DB) CountRecentNotifyEvents(ctx context.Context, windowSec int64) (int, error) {
	cutoff := time.Now().UTC().Unix() - windowSec
	var n int
	err := db.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM push_events WHERE arm = 'notify' AND sent_at >= ?`,
		cutoff).Scan(&n)
	return n, err
}

// PushEventsAroundTs returns events whose target_ts falls within ±windowSec of
// `ts`. Used by session-create reward attribution to find pushes that were
// about an hour near when the user surfed.
func (db *DB) PushEventsAroundTs(ctx context.Context, ts time.Time, windowSec int64) ([]PushEvent, error) {
	lo := ts.Unix() - windowSec
	hi := ts.Unix() + windowSec
	rows, err := db.Read.QueryContext(ctx, `
SELECT id, pull_id, target_ts, score, arm, context_key, sent_at, delivered
FROM push_events
WHERE target_ts BETWEEN ? AND ?
ORDER BY target_ts ASC`, lo, hi)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PushEvent
	for rows.Next() {
		var e PushEvent
		var targetUnix, sentUnix int64
		if err := rows.Scan(&e.ID, &e.PullID, &targetUnix, &e.Score, &e.Arm, &e.ContextKey, &sentUnix, &e.Delivered); err != nil {
			return nil, err
		}
		e.TargetTs = time.Unix(targetUnix, 0).UTC()
		e.SentAt = time.Unix(sentUnix, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// UnrewardedNotifyEventsBefore returns notify events older than `cutoff` whose
// associated bandit_pulls row has no reward attached yet — used by the
// expired-opportunity sweep to apply the notification-fatigue penalty.
func (db *DB) UnrewardedNotifyEventsBefore(ctx context.Context, cutoff time.Time) ([]PushEvent, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT e.id, e.pull_id, e.target_ts, e.score, e.arm, e.context_key, e.sent_at, e.delivered
FROM push_events e
JOIN bandit_pulls p ON p.id = e.pull_id
WHERE e.arm = 'notify'
  AND e.target_ts < ?
  AND p.reward IS NULL`, cutoff.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PushEvent
	for rows.Next() {
		var e PushEvent
		var targetUnix, sentUnix int64
		if err := rows.Scan(&e.ID, &e.PullID, &targetUnix, &e.Score, &e.Arm, &e.ContextKey, &sentUnix, &e.Delivered); err != nil {
			return nil, err
		}
		e.TargetTs = time.Unix(targetUnix, 0).UTC()
		e.SentAt = time.Unix(sentUnix, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

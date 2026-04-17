package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/bandit"
)

// BanditScope namespaces arms so "peak" and future scopes (notification etc)
// share infrastructure without colliding.
type BanditScope string

const (
	ScopePeak         BanditScope = "peak"
	ScopeNotification BanditScope = "notification"
)

// LoadArms returns the arm state for every name in arms, creating
// Beta(1,1) defaults for any that don't exist yet. It does NOT persist the
// defaults — that happens on RecordReward. This keeps the read path cheap.
func (db *DB) LoadArms(ctx context.Context, scope BanditScope, contextKey string, names []string) ([]bandit.Arm, error) {
	if len(names) == 0 {
		return nil, nil
	}
	// Fetch rows for the given (scope, context_key) and merge with defaults.
	rows, err := db.Read.QueryContext(ctx, `
SELECT arm_name, alpha, beta, pulls
FROM bandit_arms
WHERE scope = ? AND context_key = ?
`, string(scope), contextKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byName := make(map[string]bandit.Arm, len(names))
	for rows.Next() {
		var a bandit.Arm
		if err := rows.Scan(&a.Name, &a.Alpha, &a.Beta, &a.Pulls); err != nil {
			return nil, err
		}
		byName[a.Name] = a
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]bandit.Arm, 0, len(names))
	for _, n := range names {
		if a, ok := byName[n]; ok {
			out = append(out, a)
		} else {
			out = append(out, bandit.Arm{Name: n, Alpha: 1, Beta: 1})
		}
	}
	return out, nil
}

// TotalPulls returns the sum of pulls across arms in a scope/context. Used to
// decide whether a context has enough data to be trustworthy.
func (db *DB) TotalPulls(ctx context.Context, scope BanditScope, contextKey string) (int, error) {
	var n sql.NullInt64
	err := db.Read.QueryRowContext(ctx, `
SELECT COALESCE(SUM(pulls), 0) FROM bandit_arms WHERE scope = ? AND context_key = ?
`, string(scope), contextKey).Scan(&n)
	if err != nil {
		return 0, err
	}
	return int(n.Int64), nil
}

// RecordReward applies a graded reward in [0,1] to (scope, context, arm) and
// upserts the row. Idempotent against concurrent callers via ON CONFLICT.
func (db *DB) RecordReward(ctx context.Context, scope BanditScope, contextKey, armName string, reward float64) error {
	now := time.Now().UTC().Unix()
	current, err := db.LoadArms(ctx, scope, contextKey, []string{armName})
	if err != nil {
		return err
	}
	a := bandit.Update(current[0], reward)
	_, err = db.Write.ExecContext(ctx, `
INSERT INTO bandit_arms (scope, context_key, arm_name, alpha, beta, pulls, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(scope, context_key, arm_name) DO UPDATE SET
  alpha      = excluded.alpha,
  beta       = excluded.beta,
  pulls      = excluded.pulls,
  updated_at = excluded.updated_at
`, string(scope), contextKey, armName, a.Alpha, a.Beta, a.Pulls, now)
	return err
}

// RecordPull writes a recommend-time audit row to bandit_pulls. Reward and
// session_id are filled in later via AttachPullReward.
func (db *DB) RecordPull(ctx context.Context, scope BanditScope, contextKey, recommended string) (int64, error) {
	res, err := db.Write.ExecContext(ctx, `
INSERT INTO bandit_pulls (scope, context_key, recommended, pulled_at)
VALUES (?, ?, ?, ?)
`, string(scope), contextKey, recommended, time.Now().UTC().Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AttachPullReward links a pull row to the resulting session + its reward,
// and records what the user actually chose (chosen may differ from recommended).
// No-op if pullID is 0.
func (db *DB) AttachPullReward(ctx context.Context, pullID, sessionID int64, chosen string, reward float64) error {
	if pullID == 0 {
		return nil
	}
	_, err := db.Write.ExecContext(ctx, `
UPDATE bandit_pulls
SET chosen = ?, session_id = ?, reward = ?, recorded_at = ?
WHERE id = ?
`, chosen, sessionID, reward, time.Now().UTC().Unix(), pullID)
	return err
}

// ListArms returns all arms in a scope+context, for display / debugging.
func (db *DB) ListArms(ctx context.Context, scope BanditScope, contextKey string) ([]bandit.Arm, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT arm_name, alpha, beta, pulls
FROM bandit_arms
WHERE scope = ? AND context_key = ?
ORDER BY arm_name ASC
`, string(scope), contextKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []bandit.Arm
	for rows.Next() {
		var a bandit.Arm
		if err := rows.Scan(&a.Name, &a.Alpha, &a.Beta, &a.Pulls); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

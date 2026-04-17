package push

import (
	"context"
	"fmt"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/store"
)

// rewardWindow is how far before/after a logged session we look for a push
// event to attribute. Wider than the notify cooldown so the reward actually
// lines up with the session the user went and surfed.
const rewardWindow = 6 * time.Hour

// AttributeSession applies rewards to any push_events whose target_ts falls
// within ±rewardWindow of a session start. Called from handleSessionCreate
// right after a session row is inserted. Graded 0..1 by the user's rating.
//
//   - arm="notify": reward = rating/100 (high rating = nudge was good)
//   - arm="quiet":  reward = 1 - rating/100 (high rating on a silent window = regret)
//
// Idempotent-ish: an already-rewarded pull is left alone via the IS NULL
// filter in UnrewardedNotifyEventsBefore (for the expiry sweep) and via the
// AttachPullReward update being a set-not-insert.
func AttributeSession(ctx context.Context, db *store.DB, sessionID int64, sessionStart time.Time, rating int) error {
	events, err := db.PushEventsAroundTs(ctx, sessionStart, int64(rewardWindow/time.Second))
	if err != nil {
		return fmt.Errorf("push: events around session: %w", err)
	}
	if len(events) == 0 {
		return nil
	}
	r := float64(rating) / 100.0
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	for _, e := range events {
		reward := r
		if e.Arm == "quiet" {
			reward = 1 - r
		}
		if err := recordReward(ctx, db, e, sessionID, reward); err != nil {
			return err
		}
	}
	return nil
}

// SweepExpired applies a small fatigue penalty to notify events older than
// expiredOpportunityAge that never got a session attached. Runs hourly. This
// is how the notify arm learns "buzzing the user with no payoff is bad" even
// when the user ignores the notification entirely.
func SweepExpired(ctx context.Context, db *store.DB, now time.Time) (int, error) {
	cutoff := now.Add(-expiredOpportunityAge)
	events, err := db.UnrewardedNotifyEventsBefore(ctx, cutoff)
	if err != nil {
		return 0, fmt.Errorf("push: sweep expired: %w", err)
	}
	for _, e := range events {
		if err := recordReward(ctx, db, e, 0, expiredOpportunityReward); err != nil {
			return 0, err
		}
	}
	return len(events), nil
}

func recordReward(ctx context.Context, db *store.DB, e store.PushEvent, sessionID int64, reward float64) error {
	// Apply to the conditioned arm and, if non-empty, the marginal arm — same
	// dual-write the peak bandit does so both contexts accumulate evidence.
	if err := db.RecordReward(ctx, store.ScopeNotification, e.ContextKey, e.Arm, reward); err != nil {
		return err
	}
	if e.ContextKey != "" {
		if err := db.RecordReward(ctx, store.ScopeNotification, "", e.Arm, reward); err != nil {
			return err
		}
	}
	return db.AttachPullReward(ctx, e.PullID, sessionID, e.Arm, reward)
}

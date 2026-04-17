// Package push runs the notification bandit: once an hour, look at the next
// 24 h of forecast, decide whether to interrupt the user, and fan the push
// out to every registered device. Transport-agnostic — today we plug in the
// APNs sender; the same Scheduler will drive FCM the day the Android app ships.
package push

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/bandit"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

// minScoreEligible is the score floor below which we don't even consult the
// bandit — a 30 is never going to be worth interrupting someone over, and
// letting the bandit "learn" that would just waste evidence.
const minScoreEligible = 40

// minContextPulls mirrors the peak bandit's fallback threshold.
const minContextPulls = 3

// notifyCooldown is the minimum wall-clock gap between two notify sends. The
// scheduler still records a quiet pull while cooling down so the quiet arm
// keeps accumulating evidence.
const notifyCooldown = 24 * time.Hour

// expiredOpportunityAge is how long after target_ts a notify can go
// un-rewarded before the hourly sweep gives it the fatigue penalty.
const expiredOpportunityAge = 6 * time.Hour

// expiredOpportunityReward is the reward we pin on a notify with no matching
// session — a small penalty (not zero) so the arm learns "buzzing the user
// without follow-through is bad" without being crushed by it.
const expiredOpportunityReward = 0.2

var notifyArms = []string{"notify", "quiet"}

// Payload is the transport-neutral alert body. Senders translate this to their
// native shape (aps for APNs, notification+data for FCM).
type Payload struct {
	Title    string
	Body     string
	TargetTs time.Time
}

// SendResult is the canonical per-device outcome. Senders normalize their
// platform-specific error shapes into this struct so the scheduler's
// bookkeeping is uniform.
type SendResult struct {
	OK          bool
	RemoveToken bool
	Reason      string
	Err         error
}

// Sender is what the scheduler needs from each transport.
type Sender interface {
	Platform() string
	Send(ctx context.Context, token string, p Payload) SendResult
}

// Scheduler holds the DB and the platform senders indexed by the string
// values stored in push_devices.platform.
type Scheduler struct {
	DB      *store.DB
	Senders map[string]Sender // key: "apns" | "fcm"
	Logger  *log.Logger
	Now     func() time.Time // injectable for tests
}

// New returns a scheduler with sensible defaults. Pass nil logger to use the
// stdlib default.
func New(db *store.DB, senders ...Sender) *Scheduler {
	m := make(map[string]Sender, len(senders))
	for _, s := range senders {
		m[s.Platform()] = s
	}
	return &Scheduler{DB: db, Senders: m, Logger: log.Default(), Now: time.Now}
}

// RunResult summarizes one Run tick so callers can log or test.
type RunResult struct {
	Decision        string // "notify" | "quiet" | "rate-limited" | "no-candidate"
	ContextKey      string
	TargetTs        time.Time
	Score           int
	PullID          int64
	EventID         int64
	DevicesAttempted int
	DevicesOK        int
	DevicesRemoved  int
}

// Run executes one bandit tick. It always records a pull (even when the
// answer is "quiet" or we're rate-limited) so the quiet arm keeps getting
// evidence. Callers typically invoke this hourly.
func (s *Scheduler) Run(ctx context.Context) (RunResult, error) {
	now := s.Now().UTC()
	candidate, ok, err := s.bestCandidate(ctx, now)
	if err != nil {
		return RunResult{}, fmt.Errorf("push: find candidate: %w", err)
	}
	if !ok {
		return RunResult{Decision: "no-candidate"}, nil
	}

	contextKey := notifyContextKey(candidate)
	useKey := contextKey
	if n, _ := s.DB.TotalPulls(ctx, store.ScopeNotification, contextKey); n < minContextPulls {
		useKey = ""
	}

	rateLimited, err := s.rateLimited(ctx, now)
	if err != nil {
		return RunResult{}, fmt.Errorf("push: rate-limit check: %w", err)
	}

	arm := "quiet"
	if !rateLimited {
		arms, err := s.DB.LoadArms(ctx, store.ScopeNotification, useKey, notifyArms)
		if err != nil {
			return RunResult{}, fmt.Errorf("push: load arms: %w", err)
		}
		rec := bandit.Sample(arms, nil)
		arm = rec.Arm
	}

	pullID, err := s.DB.RecordPull(ctx, store.ScopeNotification, contextKey, arm)
	if err != nil {
		return RunResult{}, fmt.Errorf("push: record pull: %w", err)
	}

	decision := arm
	if rateLimited {
		decision = "rate-limited"
	}
	result := RunResult{
		Decision:   decision,
		ContextKey: contextKey,
		TargetTs:   candidate.Ts,
		Score:      candidate.Score,
		PullID:     pullID,
	}

	if arm != "notify" {
		evID, err := s.DB.InsertPushEvent(ctx, pullID, candidate.Ts, candidate.Score, arm, contextKey, 0)
		if err != nil {
			return result, fmt.Errorf("push: insert event: %w", err)
		}
		result.EventID = evID
		return result, nil
	}

	payload := Payload{
		Title:    notifyTitle(candidate),
		Body:     notifyBody(candidate),
		TargetTs: candidate.Ts,
	}
	delivered, attempted, removed := s.dispatch(ctx, payload)
	evID, err := s.DB.InsertPushEvent(ctx, pullID, candidate.Ts, candidate.Score, arm, contextKey, delivered)
	if err != nil {
		return result, fmt.Errorf("push: insert event: %w", err)
	}
	result.EventID = evID
	result.DevicesAttempted = attempted
	result.DevicesOK = delivered
	result.DevicesRemoved = removed
	return result, nil
}

// bestCandidate returns the highest-scoring forecast hour in the next 24 h
// that's at or above the eligibility floor and still in the future.
func (s *Scheduler) bestCandidate(ctx context.Context, now time.Time) (store.ForecastHour, bool, error) {
	rows, err := s.DB.ForecastHourlyBetween(ctx, now.Unix(), now.Add(24*time.Hour).Unix())
	if err != nil {
		return store.ForecastHour{}, false, err
	}
	var best store.ForecastHour
	found := false
	for _, h := range rows {
		if h.Score < minScoreEligible {
			continue
		}
		if !h.Ts.After(now) {
			continue
		}
		if !found || h.Score > best.Score {
			best = h
			found = true
		}
	}
	return best, found, nil
}

func (s *Scheduler) rateLimited(ctx context.Context, now time.Time) (bool, error) {
	n, err := s.DB.CountRecentNotifyEvents(ctx, int64(notifyCooldown/time.Second))
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// dispatch fans a payload out to every live device across all platforms.
// Returns (delivered, attempted, removed). "removed" counts devices APNs
// told us to forget (uninstalled app or rotated token).
func (s *Scheduler) dispatch(ctx context.Context, p Payload) (delivered, attempted, removed int) {
	for platform, sender := range s.Senders {
		devices, err := s.DB.ListPushDevices(ctx, platform)
		if err != nil {
			s.Logger.Printf("push: list %s devices: %v", platform, err)
			continue
		}
		for _, d := range devices {
			attempted++
			res := sender.Send(ctx, d.Token, p)
			switch {
			case res.OK:
				delivered++
				if err := s.DB.MarkPushDeviceOK(ctx, d.ID); err != nil {
					s.Logger.Printf("push: mark ok %d: %v", d.ID, err)
				}
			case res.RemoveToken:
				removed++
				if err := s.DB.DeletePushDevice(ctx, d.Platform, d.Token); err != nil {
					s.Logger.Printf("push: delete device %d: %v", d.ID, err)
				}
			default:
				reason := res.Reason
				if res.Err != nil {
					reason = res.Err.Error()
				}
				s.Logger.Printf("push: %s token %d failed: %s", d.Platform, d.ID, reason)
				if err := s.DB.MarkPushDeviceFailed(ctx, d.ID); err != nil {
					s.Logger.Printf("push: mark failed %d: %v", d.ID, err)
				}
			}
		}
	}
	return delivered, attempted, removed
}

// notifyContextKey buckets a forecast hour into a coarse (score, weekday-or-weekend)
// key. Keeping it small means a handful of sessions saturate each bucket; we
// fall back to marginal until TotalPulls crosses minContextPulls.
func notifyContextKey(h store.ForecastHour) string {
	return fmt.Sprintf("score=%s,day=%s", scoreBucket(h.Score), dayBucket(h.Ts))
}

func scoreBucket(score int) string {
	switch {
	case score >= 80:
		return "80+"
	case score >= 70:
		return "70-80"
	case score >= 60:
		return "60-70"
	default:
		return "50-60" // score floor is 40 but we only notify from 40; sub-50 is "below"
	}
}

func dayBucket(t time.Time) string {
	wd := t.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return "weekend"
	}
	return "weekday"
}

// notifyTitle and notifyBody build the alert text. Kept tiny — APNs body
// alerts show maybe 4 lines on lock screen and nobody wants to read more.
func notifyTitle(h store.ForecastHour) string {
	return fmt.Sprintf("%s at Fort Pierce", scoring.Label(h.Score))
}

func notifyBody(h store.ForecastHour) string {
	return fmt.Sprintf("%d · %.1f ft @ %.0fs · %.0f kt · tide %.1f ft",
		h.Score, h.SwellHFt, h.SwellPS, h.WindKt, h.TideFt)
}

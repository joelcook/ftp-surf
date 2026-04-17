package push

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/bandit"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

type fakeSender struct {
	mu       sync.Mutex
	calls    int
	payloads []Payload
	tokens   []string
	next     SendResult // what to return next (zero = OK)
}

func (f *fakeSender) Platform() string { return "apns" }

func (f *fakeSender) Send(ctx context.Context, token string, p Payload) SendResult {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.payloads = append(f.payloads, p)
	f.tokens = append(f.tokens, token)
	if f.next == (SendResult{}) {
		return SendResult{OK: true}
	}
	r := f.next
	f.next = SendResult{}
	return r
}

// setupDB opens a fresh sqlite file in t.TempDir and runs all migrations.
func setupDB(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// biasNotifyArm pumps the bandit_arms table so Thompson sampling lands on
// "notify" with near-certainty. Without this, a fresh Beta(1,1) marginal is a
// 50/50 coin flip and the tests flake on the draw. Applies across both the
// conditioned and marginal contexts so whichever useKey the scheduler picks,
// notify wins.
func biasNotifyArm(t *testing.T, db *store.DB, contextKey string) {
	t.Helper()
	for i := 0; i < 40; i++ {
		if err := db.RecordReward(context.Background(), store.ScopeNotification, contextKey, "notify", 1.0); err != nil {
			t.Fatalf("bias notify: %v", err)
		}
		if err := db.RecordReward(context.Background(), store.ScopeNotification, contextKey, "quiet", 0.0); err != nil {
			t.Fatalf("bias quiet: %v", err)
		}
	}
}

func seedForecast(t *testing.T, db *store.DB, ts time.Time, score int) {
	t.Helper()
	h := store.ForecastHour{
		Ts:            ts,
		ComputedAt:    ts,
		CoeffsVersion: "test",
		Score:         score,
		Generic:       score,
		SwellHFt:      4,
		SwellPS:       11,
		SwellDirDeg:   90,
		WindKt:        5,
		WindDir:       270,
		TideFt:        2.5,
	}
	if err := db.UpsertForecastHourly(context.Background(), nil, h); err != nil {
		t.Fatalf("seed forecast: %v", err)
	}
}

func TestSchedulerNotifiesOnHighScore(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)

	target := now.Add(3 * time.Hour)
	seedForecast(t, db, target, 85)
	biasNotifyArm(t, db, "")
	biasNotifyArm(t, db, "score=80+,day=weekday")

	if err := db.UpsertPushDevice(ctx, "apns", "tokenA", "inst-1"); err != nil {
		t.Fatalf("register: %v", err)
	}

	fake := &fakeSender{}
	sched := &Scheduler{DB: db, Senders: map[string]Sender{"apns": fake}, Now: func() time.Time { return now }}

	res, err := sched.Run(ctx)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Decision != "notify" {
		t.Errorf("decision: want notify, got %q", res.Decision)
	}
	if res.Score != 85 {
		t.Errorf("score: want 85, got %d", res.Score)
	}
	if res.DevicesAttempted != 1 || res.DevicesOK != 1 {
		t.Errorf("devices: want 1/1, got %d/%d", res.DevicesOK, res.DevicesAttempted)
	}
	if fake.calls != 1 {
		t.Errorf("sender calls: want 1, got %d", fake.calls)
	}
	if fake.payloads[0].TargetTs.Unix() != target.Unix() {
		t.Errorf("target_ts: want %d, got %d", target.Unix(), fake.payloads[0].TargetTs.Unix())
	}
}

func TestSchedulerRateLimitsWithinCooldown(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)
	seedForecast(t, db, now.Add(2*time.Hour), 80)
	biasNotifyArm(t, db, "")
	biasNotifyArm(t, db, "score=80+,day=weekday")
	_ = db.UpsertPushDevice(ctx, "apns", "tokenA", "inst-1")

	fake := &fakeSender{}
	sched := &Scheduler{DB: db, Senders: map[string]Sender{"apns": fake}, Now: func() time.Time { return now }}

	if _, err := sched.Run(ctx); err != nil {
		t.Fatalf("first run: %v", err)
	}
	// Second run an hour later — well within the 24 h cooldown.
	sched.Now = func() time.Time { return now.Add(1 * time.Hour) }
	res, err := sched.Run(ctx)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if res.Decision != "rate-limited" {
		t.Errorf("second run decision: want rate-limited, got %q", res.Decision)
	}
	if fake.calls != 1 {
		t.Errorf("sender calls: want 1 (only first run), got %d", fake.calls)
	}
}

func TestSchedulerNoCandidateBelowFloor(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)
	seedForecast(t, db, now.Add(2*time.Hour), 25) // under minScoreEligible
	_ = db.UpsertPushDevice(ctx, "apns", "tokenA", "inst-1")

	fake := &fakeSender{}
	sched := &Scheduler{DB: db, Senders: map[string]Sender{"apns": fake}, Now: func() time.Time { return now }}

	res, err := sched.Run(ctx)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Decision != "no-candidate" {
		t.Errorf("decision: want no-candidate, got %q", res.Decision)
	}
	if fake.calls != 0 {
		t.Errorf("sender calls: want 0, got %d", fake.calls)
	}
}

func TestSchedulerPrunesUnregisteredTokens(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)
	seedForecast(t, db, now.Add(2*time.Hour), 85)
	biasNotifyArm(t, db, "")
	biasNotifyArm(t, db, "score=80+,day=weekday")
	_ = db.UpsertPushDevice(ctx, "apns", "dead", "inst-1")

	fake := &fakeSender{next: SendResult{RemoveToken: true, Reason: "Unregistered"}}
	sched := &Scheduler{DB: db, Senders: map[string]Sender{"apns": fake}, Now: func() time.Time { return now }}

	res, err := sched.Run(ctx)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.DevicesRemoved != 1 {
		t.Errorf("removed: want 1, got %d", res.DevicesRemoved)
	}
	remaining, _ := db.ListPushDevices(ctx, "apns")
	if len(remaining) != 0 {
		t.Errorf("remaining devices: want 0, got %d", len(remaining))
	}
}

func TestAttributeSessionRewardsNotifyArm(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)
	target := now.Add(2 * time.Hour)
	seedForecast(t, db, target, 85)
	biasNotifyArm(t, db, "")
	biasNotifyArm(t, db, "score=80+,day=weekday")
	_ = db.UpsertPushDevice(ctx, "apns", "t", "i")

	// Snapshot pre-session arm state so the test can assert the delta from
	// this session's reward specifically, not the bias baseline.
	margBefore, _ := db.LoadArms(ctx, store.ScopeNotification, "", notifyArms)
	notifyBefore := armByName(margBefore, "notify")

	fake := &fakeSender{}
	sched := &Scheduler{DB: db, Senders: map[string]Sender{"apns": fake}, Now: func() time.Time { return now }}
	res, err := sched.Run(ctx)
	if err != nil || res.Decision != "notify" {
		t.Fatalf("setup run: %v decision=%s", err, res.Decision)
	}

	// User surfs 1h after the notify target_ts, rates it 80/100.
	if err := AttributeSession(ctx, db, 42, target.Add(1*time.Hour), 80); err != nil {
		t.Fatalf("attribute: %v", err)
	}

	marg, _ := db.LoadArms(ctx, store.ScopeNotification, "", notifyArms)
	notify := armByName(marg, "notify")
	if notify.Pulls != notifyBefore.Pulls+1 {
		t.Errorf("notify pulls: want %d, got %d", notifyBefore.Pulls+1, notify.Pulls)
	}
	// Reward = 0.8 → alpha += 0.8, beta += 0.2.
	if got := notify.Alpha - notifyBefore.Alpha; got < 0.75 || got > 0.85 {
		t.Errorf("notify alpha delta: want ~0.8, got %f", got)
	}
}

func TestSweepExpiredAppliesFatiguePenalty(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC)
	target := now.Add(-8 * time.Hour) // expired
	score := 80
	// Simulate a notify that already went out but never got a session.
	pullID, err := db.RecordPull(ctx, store.ScopeNotification, "score=80+,day=weekday", "notify")
	if err != nil {
		t.Fatalf("record pull: %v", err)
	}
	if _, err := db.InsertPushEvent(ctx, pullID, target, score, "notify", "score=80+,day=weekday", 1); err != nil {
		t.Fatalf("insert event: %v", err)
	}

	n, err := SweepExpired(ctx, db, now)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if n != 1 {
		t.Errorf("swept: want 1, got %d", n)
	}
	// Running again: already-rewarded pull should be filtered out.
	n2, _ := SweepExpired(ctx, db, now)
	if n2 != 0 {
		t.Errorf("second sweep: want 0, got %d", n2)
	}
}

func armByName(arms []bandit.Arm, name string) bandit.Arm {
	for _, a := range arms {
		if a.Name == name {
			return a
		}
	}
	return bandit.Arm{Name: name, Alpha: 1, Beta: 1}
}

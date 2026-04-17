package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/clock"
	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/ingest/nws"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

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

func seedHour(t *testing.T, db *store.DB, ts time.Time, score int) {
	t.Helper()
	h := store.ForecastHour{
		Ts:            ts,
		ComputedAt:    time.Now().UTC(),
		CoeffsVersion: "test-v1",
		Score:         score,
		Generic:       score - 5,
		Base:          float64(score),
		Jetty:         1.0,
		Tide:          1.0,
		Wind:          1.0,
		Shadow:        1.0,
		Bar:           1.0,
		WindKt:        5,
		WindDir:       270,
		TideFt:        2.5,
		SwellHFt:      4,
		SwellPS:       11,
		SwellDirDeg:   90,
	}
	if err := db.UpsertForecastHourly(context.Background(), nil, h); err != nil {
		t.Fatalf("seed hour: %v", err)
	}
}

func newServer(db *store.DB) *httptest.Server {
	s := New(db, forecast.Config{})
	return httptest.NewServer(s.Handler())
}

func TestHandleNow(t *testing.T) {
	db := setupDB(t)
	floor := clock.FloorHour(time.Now().UTC())
	seedHour(t, db, floor, 72)
	for i := 1; i < 12; i++ {
		seedHour(t, db, floor.Add(time.Duration(i)*time.Hour), 30+i*3)
	}

	ts := newServer(db)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/now")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status: %d", res.StatusCode)
	}
	var got nowResponse
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.HasForecast {
		t.Fatal("expected has_forecast")
	}
	if got.Current == nil || got.Current.Score != 72 {
		t.Fatalf("current: want score 72, got %+v", got.Current)
	}
	if got.Current.Label == "" {
		t.Error("current.label should be populated")
	}
	switch got.Current.ParkAccess {
	case "pass", "open":
	default:
		t.Errorf("current.park_access: unexpected %q", got.Current.ParkAccess)
	}
}

func TestApplyLightning_WarningWinsOverWatch(t *testing.T) {
	h := Hour{Ts: time.Date(2026, 4, 17, 16, 0, 0, 0, time.UTC)}
	alerts := []nws.Alert{
		{
			Event:   "Severe Thunderstorm Watch",
			Onset:   time.Date(2026, 4, 17, 14, 0, 0, 0, time.UTC),
			Expires: time.Date(2026, 4, 17, 22, 0, 0, 0, time.UTC),
		},
		{
			Event:   "Severe Thunderstorm Warning",
			Onset:   time.Date(2026, 4, 17, 15, 45, 0, 0, time.UTC),
			Expires: time.Date(2026, 4, 17, 16, 30, 0, 0, time.UTC),
		},
	}
	applyLightning(&h, alerts)
	if h.LightningRisk != "warning" {
		t.Fatalf("want warning, got %q", h.LightningRisk)
	}
	if h.LightningEvent != "Severe Thunderstorm Warning" {
		t.Fatalf("want warning event, got %q", h.LightningEvent)
	}
}

func TestApplyLightning_NoOverlap(t *testing.T) {
	h := Hour{Ts: time.Date(2026, 4, 18, 8, 0, 0, 0, time.UTC)}
	alerts := []nws.Alert{
		{
			Event:   "Severe Thunderstorm Warning",
			Onset:   time.Date(2026, 4, 17, 15, 45, 0, 0, time.UTC),
			Expires: time.Date(2026, 4, 17, 16, 30, 0, 0, time.UTC),
		},
	}
	applyLightning(&h, alerts)
	if h.LightningRisk != "" {
		t.Fatalf("want empty risk, got %q", h.LightningRisk)
	}
}

func TestHandleForecast(t *testing.T) {
	db := setupDB(t)
	floor := clock.FloorHour(time.Now().UTC())
	for i := 0; i < 6; i++ {
		seedHour(t, db, floor.Add(time.Duration(i)*time.Hour), 40+i)
	}

	ts := newServer(db)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/forecast?hours=6")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	var got forecastResponse
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Hours) != 6 {
		t.Fatalf("hours: want 6, got %d", len(got.Hours))
	}
	if got.CoeffsVersion != "test-v1" {
		t.Errorf("coeffs_version: want test-v1, got %q", got.CoeffsVersion)
	}
	for i, h := range got.Hours {
		if h.Score != 40+i {
			t.Errorf("hour[%d].score: want %d, got %d", i, 40+i, h.Score)
		}
	}
}

func TestHandleSessionsCreateAndList(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	if err := db.SeedCoefficients(ctx, scoring.DefaultV1()); err != nil {
		t.Fatalf("seed coeffs: %v", err)
	}
	start := clock.FloorHour(time.Now().UTC())
	seedHour(t, db, start, 60)

	ts := newServer(db)
	defer ts.Close()

	body := SessionDraftJSON{
		SessionStart: start,
		Rating:       75,
		Peak:         "first",
		BarState:     "normal",
	}
	buf, _ := json.Marshal(body)
	res, err := http.Post(ts.URL+"/api/sessions", "application/json", bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("post status: %d", res.StatusCode)
	}
	var created map[string]int64
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created["id"] == 0 {
		t.Fatal("expected id > 0")
	}

	listRes, err := http.Get(ts.URL + "/api/sessions?limit=10")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	defer listRes.Body.Close()
	var got sessionsResponse
	if err := json.NewDecoder(listRes.Body).Decode(&got); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(got.Sessions) != 1 {
		t.Fatalf("sessions: want 1, got %d", len(got.Sessions))
	}
	s := got.Sessions[0]
	if s.Rating != 75 || s.Peak != "first" {
		t.Errorf("session fields wrong: %+v", s)
	}
	if s.ForecastScore == nil || *s.ForecastScore != 60 {
		t.Errorf("forecast_score: want 60, got %v", s.ForecastScore)
	}
	if s.Delta == nil || *s.Delta != 15 {
		t.Errorf("delta: want 15, got %v", s.Delta)
	}
}

func TestHandleSessionsCreateRejectsBadRating(t *testing.T) {
	db := setupDB(t)
	ts := newServer(db)
	defer ts.Close()

	body := SessionDraftJSON{
		SessionStart: time.Now().UTC(),
		Rating:       150,
	}
	buf, _ := json.Marshal(body)
	res, err := http.Post(ts.URL+"/api/sessions", "application/json", bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: want 400, got %d", res.StatusCode)
	}
}

func TestHandlePeak(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	if err := db.SeedCoefficients(ctx, scoring.DefaultV1()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	floor := clock.FloorHour(time.Now().UTC())
	seedHour(t, db, floor, 70)

	ts := newServer(db)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/peak")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status: %d", res.StatusCode)
	}
	var got peakResponse
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Recommended == "" {
		t.Error("recommended empty")
	}
	if got.PullID == 0 {
		t.Error("expected pull_id > 0")
	}
	if len(got.ArmStates) != len(peakArms) {
		t.Errorf("arm_states: want %d, got %d", len(peakArms), len(got.ArmStates))
	}
}

func TestHandleCalibration(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	if err := db.SeedCoefficients(ctx, scoring.DefaultV1()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	start := clock.FloorHour(time.Now().UTC())

	// Insert three sessions with a known bias: rating consistently beats
	// forecast by 10 points.
	for i := 0; i < 3; i++ {
		ts := start.Add(time.Duration(-i-1) * time.Hour)
		seedHour(t, db, ts, 50)
		fs := 50
		gs := 45
		_, err := db.InsertSession(ctx, store.SessionDraft{
			SessionStart:  ts,
			Rating:        60,
			Peak:          "first",
			BarState:      scoring.BarNormal,
			ForecastScore: &fs,
			GenericScore:  &gs,
			CoeffsVersion: "test-v1",
			Inputs:        scoring.Inputs{At: ts, BarState: scoring.BarNormal},
		})
		if err != nil {
			t.Fatalf("insert session: %v", err)
		}
	}

	s := newServer(db)
	defer s.Close()
	res, err := http.Get(s.URL + "/api/calibration")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	var got calibrationResponse
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Count != 3 {
		t.Errorf("count: want 3, got %d", got.Count)
	}
	if got.MeanBias != 10 {
		t.Errorf("mean_bias: want 10, got %v", got.MeanBias)
	}
	if len(got.RecentResiduals) != 3 {
		t.Errorf("recent_residuals: want 3, got %d", len(got.RecentResiduals))
	}
}

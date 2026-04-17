package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

func newTestServer(t *testing.T) (*Server, *store.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.SeedCoefficients(context.Background(), scoring.DefaultV1()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	s, err := New(db, forecast.Config{BuoyStation: "41114", BarState: scoring.BarUnknown}, "")
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return s, db
}

func TestHandleIndex_EmptyDB(t *testing.T) {
	s, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "No forecast yet") {
		t.Errorf("expected empty-state message, got: %s", body[:min(400, len(body))])
	}
}

func TestHandleIndex_Populated(t *testing.T) {
	s, db := newTestServer(t)
	ctx := context.Background()
	ts := time.Now().UTC().Truncate(time.Hour)
	for i := 0; i < 48; i++ {
		h := store.ForecastHour{
			Ts:            ts.Add(time.Duration(i) * time.Hour),
			ComputedAt:    time.Now().UTC(),
			CoeffsVersion: "test-v1",
			Score:         55 + (i % 20),
			Generic:       50 + (i % 20),
			Base:          55, Jetty: 1.0, Tide: 1.0, Wind: 1.0, Shadow: 1.0, Bar: 1.0,
			WindKt: 8, WindDir: 270,
			TideFt:   2.3,
			SwellHFt: 3.5, SwellPS: 11, SwellDirDeg: 90,
		}
		if err := db.UpsertForecastHourly(ctx, nil, h); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, s := range []string{"Fort Pierce Inlet", "Upcoming Forecast", "forecast-payload"} {
		if !strings.Contains(body, s) {
			t.Errorf("body missing %q", s)
		}
	}
}

func TestHandleForecast_Populated(t *testing.T) {
	s, db := newTestServer(t)
	ctx := context.Background()
	ts := time.Now().UTC().Truncate(time.Hour)
	for i := 0; i < 72; i++ {
		h := store.ForecastHour{
			Ts:            ts.Add(time.Duration(i) * time.Hour),
			ComputedAt:    time.Now().UTC(),
			CoeffsVersion: "test-v1",
			Score:         40 + (i % 40),
			Generic:       38 + (i % 40),
			Base:          50, Jetty: 1.0, Tide: 1.0, Wind: 1.0, Shadow: 1.0, Bar: 1.0,
			SwellHFt: 3, SwellPS: 10, SwellDirDeg: 90,
		}
		if err := db.UpsertForecastHourly(ctx, nil, h); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/forecast", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Next 7 days") {
		t.Errorf("missing page heading")
	}
	if !strings.Contains(body, "forecast-payload") {
		t.Errorf("missing payload script")
	}
}

func TestHandleForecast_EmptyDB(t *testing.T) {
	s, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/forecast", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
}

func TestHandleSessions_EmptyDB(t *testing.T) {
	s, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/sessions", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Log a session") {
		t.Errorf("expected form heading")
	}
}

func TestHandleSessionCreate_BadRating(t *testing.T) {
	s, _ := newTestServer(t)
	form := url.Values{}
	form.Set("session_start", "2026-04-17T08:00")
	form.Set("rating", "200") // out of range
	req := httptest.NewRequest(http.MethodPost, "/sessions/new", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "rating must be 0-100") {
		t.Errorf("expected rating error message")
	}
}

func TestHandleSessionCreate_Success(t *testing.T) {
	s, db := newTestServer(t)
	form := url.Values{}
	form.Set("session_start", "2026-04-17T08:00")
	form.Set("rating", "65")
	form.Set("peak", "first")
	form.Set("bar_state", "normal")
	form.Set("notes", "peaky on the inside")
	req := httptest.NewRequest(http.MethodPost, "/sessions/new", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status: got %d, want 303", rec.Code)
	}
	sess, err := db.ListRecentSessions(context.Background(), 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(sess) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sess))
	}
	if sess[0].Rating != 65 {
		t.Errorf("rating: got %d, want 65", sess[0].Rating)
	}
	if !sess[0].Notes.Valid || sess[0].Notes.String != "peaky on the inside" {
		t.Errorf("notes: got %q", sess[0].Notes.String)
	}
}

func TestHandleHealth_EmptyDB(t *testing.T) {
	s, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("content-type: got %q", got)
	}
}

func TestBestWindows(t *testing.T) {
	base := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	mk := func(scores ...int) []store.ForecastHour {
		out := make([]store.ForecastHour, len(scores))
		for i, s := range scores {
			out[i] = store.ForecastHour{Ts: base.Add(time.Duration(i) * time.Hour), Score: s}
		}
		return out
	}
	hours := mk(5, 10, 40, 50, 45, 10, 5, 5, 60, 70, 55, 10)
	got := bestWindows(hours, 5)
	if len(got) != 2 {
		t.Fatalf("expected 2 windows, got %d: %+v", len(got), got)
	}
	// Peak-sorted: second window peaks at 70, first at 50.
	if got[0].Peak != 70 {
		t.Errorf("top peak: got %d, want 70", got[0].Peak)
	}
	if got[0].Hours != 3 {
		t.Errorf("top window length: got %d, want 3", got[0].Hours)
	}
}

func TestCardinal(t *testing.T) {
	cases := []struct {
		deg  float64
		want string
	}{
		{0, "N"}, {45, "NE"}, {90, "E"}, {180, "S"}, {270, "W"}, {360, "N"},
	}
	for _, c := range cases {
		if got := cardinal(c.deg); got != c.want {
			t.Errorf("cardinal(%v): got %q, want %q", c.deg, got, c.want)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

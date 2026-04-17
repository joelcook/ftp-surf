package openmeteo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseWindForecast_Fixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "wind.json"))
	if err != nil {
		t.Fatal(err)
	}
	records, err := ParseWindForecast(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(records) < 168 {
		t.Fatalf("expected ~168 hourly records (7 days), got %d", len(records))
	}
	first := records[0]
	want := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	if !first.Time.Equal(want) {
		t.Errorf("first time = %v, want %v", first.Time, want)
	}
	if first.SpeedKt == nil || *first.SpeedKt != 6.6 {
		t.Errorf("SpeedKt = %v, want 6.6", first.SpeedKt)
	}
	if first.DirDeg == nil || *first.DirDeg != 93 {
		t.Errorf("DirDeg = %v, want 93", first.DirDeg)
	}
	if first.GustKt == nil || *first.GustKt != 8.2 {
		t.Errorf("GustKt = %v, want 8.2", first.GustKt)
	}
}

func TestParseMarineForecast_Fixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "marine.json"))
	if err != nil {
		t.Fatal(err)
	}
	records, err := ParseMarineForecast(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(records) < 168 {
		t.Fatalf("expected ~168 hourly records, got %d", len(records))
	}
	first := records[0]
	want := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	if !first.Time.Equal(want) {
		t.Errorf("first time = %v, want %v", first.Time, want)
	}
	if first.SwellHFt == nil || *first.SwellHFt != 1.706 {
		t.Errorf("SwellHFt = %v, want 1.706", first.SwellHFt)
	}
	if first.SwellPS == nil || *first.SwellPS != 6.45 {
		t.Errorf("SwellPS = %v, want 6.45", first.SwellPS)
	}
	if first.SwellDirDeg == nil || *first.SwellDirDeg != 71 {
		t.Errorf("SwellDirDeg = %v, want 71", first.SwellDirDeg)
	}
}

func TestFetchWindForecast_HTTP(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "wind.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("windspeed_unit") != "kn" {
			t.Errorf("windspeed_unit = %q, want kn", q.Get("windspeed_unit"))
		}
		if q.Get("hourly") != "wind_speed_10m,wind_direction_10m,wind_gusts_10m" {
			t.Errorf("hourly query wrong: %q", q.Get("hourly"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	prev := WindBaseURL
	WindBaseURL = srv.URL
	t.Cleanup(func() { WindBaseURL = prev })

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	records, err := FetchWindForecast(ctx, srv.Client(), 27.4792, -80.2878)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("no records")
	}
}

func TestFetchMarineForecast_HTTP(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "marine.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("length_unit") != "imperial" {
			t.Errorf("length_unit = %q, want imperial", q.Get("length_unit"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	prev := MarineBaseURL
	MarineBaseURL = srv.URL
	t.Cleanup(func() { MarineBaseURL = prev })

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	records, err := FetchMarineForecast(ctx, srv.Client(), 27.5417, -80.2083)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("no records")
	}
}

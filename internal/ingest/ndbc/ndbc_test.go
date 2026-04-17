package ndbc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseRealtime_Fixture(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "41114.txt"))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	records, err := ParseRealtime(f, "41114")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(records) < 10 {
		t.Fatalf("expected >=10 records, got %d", len(records))
	}

	first := records[0]
	want := time.Date(2026, 4, 17, 15, 26, 0, 0, time.UTC)
	if !first.Time.Equal(want) {
		t.Errorf("first time = %v, want %v", first.Time, want)
	}
	if first.Station != "41114" {
		t.Errorf("station = %q, want 41114", first.Station)
	}
	if first.WvhtM == nil || *first.WvhtM != 0.8 {
		t.Errorf("WVHT = %v, want 0.8", first.WvhtM)
	}
	if first.DpdS == nil || *first.DpdS != 8 {
		t.Errorf("DPD = %v, want 8", first.DpdS)
	}
	if first.ApdS == nil || *first.ApdS != 5.8 {
		t.Errorf("APD = %v, want 5.8", first.ApdS)
	}
	if first.MwdDeg == nil || *first.MwdDeg != 78 {
		t.Errorf("MWD = %v, want 78", first.MwdDeg)
	}
	if first.WtmpC == nil || *first.WtmpC != 25.9 {
		t.Errorf("WTMP = %v, want 25.9", first.WtmpC)
	}
	if first.WdirDeg != nil {
		t.Errorf("WDIR should be nil (MM), got %v", *first.WdirDeg)
	}
	if first.WspdMS != nil {
		t.Errorf("WSPD should be nil (MM), got %v", *first.WspdMS)
	}
}

func TestParseSpec_Fixture(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "41114.spec"))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	records, err := ParseSpec(f, "41114")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(records) < 10 {
		t.Fatalf("expected >=10 records, got %d", len(records))
	}

	first := records[0]
	want := time.Date(2026, 4, 17, 15, 26, 0, 0, time.UTC)
	if !first.Time.Equal(want) {
		t.Errorf("first time = %v, want %v", first.Time, want)
	}
	if first.SwellHM == nil || *first.SwellHM != 0.2 {
		t.Errorf("SwH = %v, want 0.2", first.SwellHM)
	}
	if first.SwellPS == nil || *first.SwellPS != 10.5 {
		t.Errorf("SwP = %v, want 10.5", first.SwellPS)
	}
	if first.WseaHM == nil || *first.WseaHM != 0.8 {
		t.Errorf("WWH = %v, want 0.8", first.WseaHM)
	}
	if first.WseaPS == nil || *first.WseaPS != 8.3 {
		t.Errorf("WWP = %v, want 8.3", first.WseaPS)
	}
	if first.SwellDirDeg == nil || *first.SwellDirDeg != 67.5 {
		t.Errorf("SwD ENE = %v, want 67.5", first.SwellDirDeg)
	}
	if first.WseaDirDeg == nil || *first.WseaDirDeg != 67.5 {
		t.Errorf("WWD ENE = %v, want 67.5", first.WseaDirDeg)
	}
	if first.Steepness != "" {
		t.Errorf("Steepness should be empty (N/A), got %q", first.Steepness)
	}
}

func TestCompassDeg(t *testing.T) {
	cases := map[string]float64{
		"N": 0, "NNE": 22.5, "NE": 45, "ENE": 67.5, "E": 90,
		"SE": 135, "S": 180, "SW": 225, "W": 270, "NW": 315,
	}
	for in, want := range cases {
		got := compassDeg(in)
		if got == nil || *got != want {
			t.Errorf("compassDeg(%q) = %v, want %v", in, got, want)
		}
	}
	if compassDeg("bogus") != nil {
		t.Errorf("compassDeg(bogus) should be nil")
	}
}

func TestFetchRealtime_HTTPFlow(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "41114.txt"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/41114.txt" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	prev := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() { BaseURL = prev })

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	records, err := FetchRealtime(ctx, srv.Client(), "41114")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("no records")
	}
}

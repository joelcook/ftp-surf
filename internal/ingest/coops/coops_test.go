package coops

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseHiLoPredictions_Fixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "predictions_hilo.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	preds, err := ParseHiLoPredictions(body, "8722670", "MLLW")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(preds) != 27 {
		t.Fatalf("got %d preds, want 27", len(preds))
	}
	first := preds[0]
	want := time.Date(2026, 4, 17, 0, 13, 0, 0, time.UTC)
	if !first.Time.Equal(want) {
		t.Errorf("first.Time = %v, want %v", first.Time, want)
	}
	if first.Kind != "H" {
		t.Errorf("first.Kind = %q, want H", first.Kind)
	}
	if first.LevelFt != 3.365 {
		t.Errorf("first.LevelFt = %v, want 3.365", first.LevelFt)
	}
	if first.Station != "8722670" {
		t.Errorf("first.Station = %q, want 8722670", first.Station)
	}
	if first.Datum != "MLLW" {
		t.Errorf("first.Datum = %q, want MLLW", first.Datum)
	}

	var highs, lows int
	for _, p := range preds {
		switch p.Kind {
		case "H":
			highs++
		case "L":
			lows++
		default:
			t.Errorf("unexpected kind %q", p.Kind)
		}
	}
	if highs == 0 || lows == 0 {
		t.Errorf("expected mix of H and L, got H=%d L=%d", highs, lows)
	}
}

func TestFetchHiLoPredictions_HTTPFlow(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "predictions_hilo.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("product") != "predictions" {
			t.Errorf("product=%q, want predictions", q.Get("product"))
		}
		if q.Get("interval") != "hilo" {
			t.Errorf("interval=%q, want hilo", q.Get("interval"))
		}
		if q.Get("datum") != "MLLW" {
			t.Errorf("datum=%q, want MLLW", q.Get("datum"))
		}
		if q.Get("time_zone") != "gmt" {
			t.Errorf("time_zone=%q, want gmt", q.Get("time_zone"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	prev := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() { BaseURL = prev })

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	preds, err := FetchHiLoPredictions(ctx, srv.Client(), "8722670", "MLLW")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(preds) == 0 {
		t.Fatal("no preds")
	}
}

package surfline

import (
	"os"
	"testing"
	"time"
)

func TestParseRating_Fixture(t *testing.T) {
	body, err := os.ReadFile("testdata/rating.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	run, recs, err := ParseRating(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if run.InitializedAt.IsZero() {
		t.Fatal("run init should be set")
	}
	if len(recs) < 24 {
		t.Fatalf("expected ≥24 hourly rows, got %d", len(recs))
	}
	first := recs[0]
	if first.Time.IsZero() {
		t.Fatal("first record timestamp zero")
	}
	if first.Key == "" {
		t.Fatal("first record key empty")
	}
	// Keys should come from the known 7-tier set.
	known := map[string]bool{
		"FLAT": true, "POOR": true, "POOR_TO_FAIR": true, "FAIR": true,
		"FAIR_TO_GOOD": true, "GOOD": true, "GOOD_TO_EPIC": true, "EPIC": true,
	}
	for i, r := range recs {
		if !known[r.Key] {
			t.Fatalf("unexpected rating key at %d: %q", i, r.Key)
		}
	}
}

func TestParseSurf_Fixture(t *testing.T) {
	body, err := os.ReadFile("testdata/surf.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	run, recs, err := ParseSurf(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if run.InitializedAt.IsZero() {
		t.Fatal("run init should be set")
	}
	if len(recs) < 24 {
		t.Fatalf("expected ≥24 hourly rows, got %d", len(recs))
	}
	for i, r := range recs {
		if r.MaxFt < r.MinFt {
			t.Fatalf("row %d: max %.1f < min %.1f", i, r.MaxFt, r.MinFt)
		}
		if r.Human == "" {
			t.Fatalf("row %d human empty", i)
		}
	}
}

func TestParseRating_Sequential(t *testing.T) {
	body, err := os.ReadFile("testdata/rating.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	_, recs, err := ParseRating(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for i := 1; i < len(recs); i++ {
		delta := recs[i].Time.Sub(recs[i-1].Time)
		if delta != time.Hour {
			t.Fatalf("row %d: expected 1-hour step, got %s", i, delta)
		}
	}
}

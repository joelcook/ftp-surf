package ehydro

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParse_FortPierceFixture(t *testing.T) {
	f, err := os.Open("testdata/fort_pierce.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) < 40 {
		t.Fatalf("expected ≥40 Fort Pierce records in fixture, got %d", len(recs))
	}
	for _, r := range recs {
		if !strings.Contains(strings.ToUpper(r.FeatureName), "FORT PIERCE") {
			t.Errorf("unexpected feature name: %q", r.FeatureName)
		}
		if r.District != "CESAJ" {
			t.Errorf("expected district CESAJ, got %q", r.District)
		}
		if r.DateEnd.IsZero() {
			t.Errorf("row %s: date_end is zero", r.JobID)
		}
		if r.DateEnd.Year() < 2015 || r.DateEnd.Year() > 2030 {
			t.Errorf("row %s: implausible year %d", r.JobID, r.DateEnd.Year())
		}
	}
}

func TestParse_ArcGISError(t *testing.T) {
	body := `{"error":{"code":400,"message":"Invalid where clause"}}`
	_, err := Parse(strings.NewReader(body))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "400") {
		t.Errorf("error should contain code 400: %v", err)
	}
}

func TestParse_EmptyFeatures(t *testing.T) {
	body := `{"features":[]}`
	recs, err := Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 0 {
		t.Fatalf("expected 0 recs, got %d", len(recs))
	}
}

func TestFetch_HTTPFlow(t *testing.T) {
	fixture, err := os.ReadFile("testdata/fort_pierce.json")
	if err != nil {
		t.Fatal(err)
	}
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := &Client{
		HTTPClient:      srv.Client(),
		BaseURL:         srv.URL,
		DistrictCode:    "CESAJ",
		FeatureNameLike: "%FORT PIERCE%",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	recs, err := c.Fetch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) < 40 {
		t.Fatalf("expected ≥40 records, got %d", len(recs))
	}
	for _, needle := range []string{"CESAJ", "FORT+PIERCE", "returnGeometry=false", "f=json"} {
		if !strings.Contains(gotQuery, needle) {
			t.Errorf("query should contain %q; got %s", needle, gotQuery)
		}
	}
}

func TestFetch_MissingFeatureNameFilter(t *testing.T) {
	// When FeatureNameLike is empty and DistrictCode empty, the WHERE becomes 1=1.
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"features":[]}`))
	}))
	defer srv.Close()
	c := &Client{HTTPClient: srv.Client(), BaseURL: srv.URL}
	_, err := c.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "where=1%3D1") {
		t.Errorf("expected fallback WHERE=1=1 when no filters; got %s", gotQuery)
	}
}

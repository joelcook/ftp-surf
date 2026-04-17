package nws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetch_FiltersToConvectiveAlerts(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "alerts_active.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent must be set (NWS requires it)")
		}
		w.Header().Set("Content-Type", "application/geo+json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	c := &Client{HTTPClient: srv.Client(), BaseURL: srv.URL, Lat: 27.4792, Lon: -80.2878}
	alerts, err := c.Fetch(context.Background())
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	// Expect the two thunderstorm entries, not the fog advisory.
	if len(alerts) != 2 {
		t.Fatalf("alerts: want 2 (thunderstorm warning + watch), got %d: %+v", len(alerts), alerts)
	}
	var sawWarning, sawWatch bool
	for _, a := range alerts {
		switch Risk(a.Event) {
		case "warning":
			sawWarning = true
		case "watch":
			sawWatch = true
		}
	}
	if !sawWarning || !sawWatch {
		t.Fatalf("want both warning and watch, got warning=%v watch=%v", sawWarning, sawWatch)
	}
}

func TestRisk(t *testing.T) {
	cases := map[string]string{
		"Severe Thunderstorm Warning": "warning",
		"Severe Thunderstorm Watch":   "watch",
		"Tornado Warning":             "warning",
		"Tornado Watch":               "watch",
		"Special Marine Warning":      "warning",
		"Dense Fog Advisory":          "",
	}
	for event, want := range cases {
		if got := Risk(event); got != want {
			t.Errorf("Risk(%q) = %q, want %q", event, got, want)
		}
	}
}

func TestRelevantEvent(t *testing.T) {
	relevant := []string{
		"Severe Thunderstorm Warning",
		"Tornado Watch",
		"Special Marine Warning",
	}
	ignored := []string{
		"Dense Fog Advisory",
		"Rip Current Statement",
		"Flood Advisory",
	}
	for _, e := range relevant {
		if !relevantEvent(e) {
			t.Errorf("relevantEvent(%q) = false, want true", e)
		}
	}
	for _, e := range ignored {
		if relevantEvent(e) {
			t.Errorf("relevantEvent(%q) = true, want false", e)
		}
	}
}

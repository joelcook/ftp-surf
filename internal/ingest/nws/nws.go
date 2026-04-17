// Package nws ingests active weather alerts from the US National Weather
// Service public API at api.weather.gov. We filter to the events that
// matter for surf-safety decisions — thunderstorms (sea-breeze-front
// convection is a daily summer event here) and related coastal marine
// warnings. Watches are lower-confidence, warnings are imminent.
//
// The NWS API is free but requires a descriptive User-Agent with contact
// info per https://www.weather.gov/documentation/services-web-api.
package nws

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var BaseURL = "https://api.weather.gov"

const userAgent = "ftp-surf/0.1 (joeltcook93@gmail.com)"

// Alert is the projection of a single active alert that we care about.
// ID is the NWS-provided stable URI suitable for idempotent upserts.
type Alert struct {
	ID       string
	Event    string    // e.g. "Severe Thunderstorm Warning"
	Severity string    // Minor|Moderate|Severe|Extreme|Unknown
	Headline string
	Onset    time.Time // may be zero if alert has no explicit onset
	Expires  time.Time
}

// Client fetches active alerts near a point. Lat/Lon are decimal degrees.
type Client struct {
	HTTPClient *http.Client
	BaseURL    string
	Lat        float64
	Lon        float64
}

// Fetch returns alerts currently active at the point, filtered to events
// that imply lightning / thunderstorm / tornado risk. Other NWS alerts
// (dense fog, rip currents, etc.) are dropped — those belong to a
// different overlay if we ever add one.
func (c *Client) Fetch(ctx context.Context) ([]Alert, error) {
	base := c.BaseURL
	if base == "" {
		base = BaseURL
	}
	url := fmt.Sprintf("%s/alerts/active?point=%.4f,%.4f", base, c.Lat, c.Lon)
	body, err := httpGet(ctx, c.HTTPClient, url)
	if err != nil {
		return nil, err
	}
	var env struct {
		Features []struct {
			Properties struct {
				ID       string    `json:"id"`
				Event    string    `json:"event"`
				Severity string    `json:"severity"`
				Headline string    `json:"headline"`
				Onset    time.Time `json:"onset"`
				Expires  time.Time `json:"expires"`
				Ends     time.Time `json:"ends"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("nws decode: %w", err)
	}
	var out []Alert
	for _, f := range env.Features {
		p := f.Properties
		if !relevantEvent(p.Event) {
			continue
		}
		// Prefer Expires; fall back to Ends if Expires is zero.
		expires := p.Expires
		if expires.IsZero() && !p.Ends.IsZero() {
			expires = p.Ends
		}
		if expires.IsZero() {
			// No end time — default to a 2h window so a stale row can't
			// linger forever in the UI.
			expires = time.Now().UTC().Add(2 * time.Hour)
		}
		out = append(out, Alert{
			ID:       p.ID,
			Event:    p.Event,
			Severity: p.Severity,
			Headline: p.Headline,
			Onset:    p.Onset,
			Expires:  expires,
		})
	}
	return out, nil
}

// relevantEvent keeps only alerts that indicate convective / electrical
// risk. Keyword match on event name — NWS maintains a fixed vocabulary
// (https://www.weather.gov/help-map) so substring checks are stable.
func relevantEvent(event string) bool {
	e := strings.ToLower(event)
	switch {
	case strings.Contains(e, "thunderstorm"):
		return true
	case strings.Contains(e, "tornado"):
		return true
	case strings.Contains(e, "special marine warning"):
		return true
	}
	return false
}

// Risk classifies an alert's event into our two-level risk scale:
// "warning" (imminent or occurring) beats "watch" (possible). Returns
// empty string for events that should not be surfaced.
func Risk(event string) string {
	e := strings.ToLower(event)
	if strings.Contains(e, "warning") {
		return "warning"
	}
	if strings.Contains(e, "watch") {
		return "watch"
	}
	return ""
}

func httpGet(ctx context.Context, hc *http.Client, url string) ([]byte, error) {
	if hc == nil {
		hc = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/geo+json")
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("nws GET %s: %d %s", url, res.StatusCode, strings.TrimSpace(string(body)))
	}
	return io.ReadAll(res.Body)
}

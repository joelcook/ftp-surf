// Package surfline fetches Surfline's KBYG forecast endpoints so the local
// scorer has a head-to-head comparison. We hit two endpoints per cycle:
//
//   - /kbyg/spots/forecasts/rating — 7-tier rating (POOR..EPIC) per hour
//   - /kbyg/spots/forecasts/surf   — expected surf height min/max per hour
//
// Both are keyed by Surfline's own runInitializationTimestamp so we can treat
// them the same way we treat wind_forecast/marine_forecast: each run is a
// distinct snapshot; we read the latest run when rendering.
package surfline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	RatingURL = "https://services.surfline.com/kbyg/spots/forecasts/rating"
	SurfURL   = "https://services.surfline.com/kbyg/spots/forecasts/surf"
)

const userAgent = "ftp-surf/0.1 (joeltcook93@gmail.com)"

type Client struct {
	HTTP     *http.Client
	Token    string // Surfline accesstoken
	SpotID   string
	Interval int // hours, typically 1
	Days     int // 1-16
}

// RatingRecord is a single hourly rating row from Surfline.
type RatingRecord struct {
	Time  time.Time
	Key   string  // POOR, POOR_TO_FAIR, FAIR, FAIR_TO_GOOD, GOOD, GOOD_TO_EPIC, EPIC, FLAT
	Value float64 // Surfline's own numeric rank, 0..10
}

// SurfRecord is a single hourly expected-surf-height row.
type SurfRecord struct {
	Time       time.Time
	MinFt      float64
	MaxFt      float64
	Plus       bool
	Human      string // e.g. "Knee to thigh"
	RawMinFt   *float64
	RawMaxFt   *float64
}

// Run is the Surfline model run that produced a batch of records.
type Run struct {
	InitializedAt time.Time
}

type ratingPayload struct {
	Associated struct {
		RunInit int64 `json:"runInitializationTimestamp"`
	} `json:"associated"`
	Data struct {
		Rating []struct {
			Timestamp int64 `json:"timestamp"`
			Rating    struct {
				Key   string  `json:"key"`
				Value float64 `json:"value"`
			} `json:"rating"`
		} `json:"rating"`
	} `json:"data"`
}

type surfPayload struct {
	Associated struct {
		RunInit int64 `json:"runInitializationTimestamp"`
	} `json:"associated"`
	Data struct {
		Surf []struct {
			Timestamp int64 `json:"timestamp"`
			Surf      struct {
				Min    float64 `json:"min"`
				Max    float64 `json:"max"`
				Plus   bool    `json:"plus"`
				Human  string  `json:"humanRelation"`
				Raw    struct {
					Min *float64 `json:"min"`
					Max *float64 `json:"max"`
				} `json:"raw"`
			} `json:"surf"`
		} `json:"surf"`
	} `json:"data"`
}

// FetchRating pulls the hourly rating forecast.
func (c *Client) FetchRating(ctx context.Context) (Run, []RatingRecord, error) {
	body, err := c.get(ctx, RatingURL, nil)
	if err != nil {
		return Run{}, nil, err
	}
	return ParseRating(body)
}

// FetchSurf pulls the hourly surf-height forecast.
func (c *Client) FetchSurf(ctx context.Context) (Run, []SurfRecord, error) {
	body, err := c.get(ctx, SurfURL, map[string]string{"units[waveHeight]": "FT"})
	if err != nil {
		return Run{}, nil, err
	}
	return ParseSurf(body)
}

func ParseRating(body []byte) (Run, []RatingRecord, error) {
	var p ratingPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Run{}, nil, fmt.Errorf("surfline rating decode: %w", err)
	}
	run := Run{InitializedAt: time.Unix(p.Associated.RunInit, 0).UTC()}
	out := make([]RatingRecord, 0, len(p.Data.Rating))
	for _, r := range p.Data.Rating {
		out = append(out, RatingRecord{
			Time:  time.Unix(r.Timestamp, 0).UTC(),
			Key:   r.Rating.Key,
			Value: r.Rating.Value,
		})
	}
	return run, out, nil
}

func ParseSurf(body []byte) (Run, []SurfRecord, error) {
	var p surfPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Run{}, nil, fmt.Errorf("surfline surf decode: %w", err)
	}
	run := Run{InitializedAt: time.Unix(p.Associated.RunInit, 0).UTC()}
	out := make([]SurfRecord, 0, len(p.Data.Surf))
	for _, r := range p.Data.Surf {
		out = append(out, SurfRecord{
			Time:     time.Unix(r.Timestamp, 0).UTC(),
			MinFt:    r.Surf.Min,
			MaxFt:    r.Surf.Max,
			Plus:     r.Surf.Plus,
			Human:    r.Surf.Human,
			RawMinFt: r.Surf.Raw.Min,
			RawMaxFt: r.Surf.Raw.Max,
		})
	}
	return run, out, nil
}

func (c *Client) get(ctx context.Context, base string, extra map[string]string) ([]byte, error) {
	if c.HTTP == nil {
		c.HTTP = http.DefaultClient
	}
	if c.SpotID == "" {
		return nil, fmt.Errorf("surfline: spotID required")
	}
	if c.Token == "" {
		return nil, fmt.Errorf("surfline: token required")
	}
	days := c.Days
	if days <= 0 {
		days = 7
	}
	interval := c.Interval
	if interval <= 0 {
		interval = 1
	}
	q := url.Values{}
	q.Set("spotId", c.SpotID)
	q.Set("days", fmt.Sprintf("%d", days))
	q.Set("intervalHours", fmt.Sprintf("%d", interval))
	q.Set("cacheEnabled", "true")
	q.Set("accesstoken", c.Token)
	for k, v := range extra {
		q.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("surfline %s: status %d", base, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

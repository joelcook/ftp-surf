package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var WindBaseURL = "https://api.open-meteo.com/v1/forecast"

type WindRecord struct {
	Time     time.Time
	SpeedKt  *float64
	DirDeg   *float64
	GustKt   *float64
}

type windPayload struct {
	Hourly struct {
		Time               []string   `json:"time"`
		WindSpeed10m       []*float64 `json:"wind_speed_10m"`
		WindDirection10m   []*float64 `json:"wind_direction_10m"`
		WindGusts10m       []*float64 `json:"wind_gusts_10m"`
	} `json:"hourly"`
}

// FetchWindForecast pulls 7 days of hourly wind for the given point.
func FetchWindForecast(ctx context.Context, client *http.Client, lat, lon float64) ([]WindRecord, error) {
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("hourly", "wind_speed_10m,wind_direction_10m,wind_gusts_10m")
	q.Set("windspeed_unit", "kn")
	q.Set("forecast_days", "7")
	q.Set("timezone", "GMT")

	body, err := httpGet(ctx, client, WindBaseURL+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	return ParseWindForecast(body)
}

func ParseWindForecast(body []byte) ([]WindRecord, error) {
	var p windPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("openmeteo wind decode: %w", err)
	}
	n := len(p.Hourly.Time)
	if len(p.Hourly.WindSpeed10m) != n || len(p.Hourly.WindDirection10m) != n || len(p.Hourly.WindGusts10m) != n {
		return nil, fmt.Errorf("openmeteo wind: parallel arrays length mismatch")
	}
	out := make([]WindRecord, 0, n)
	for i, ts := range p.Hourly.Time {
		t, err := time.ParseInLocation("2006-01-02T15:04", ts, time.UTC)
		if err != nil {
			continue
		}
		out = append(out, WindRecord{
			Time:    t,
			SpeedKt: p.Hourly.WindSpeed10m[i],
			DirDeg:  p.Hourly.WindDirection10m[i],
			GustKt:  p.Hourly.WindGusts10m[i],
		})
	}
	return out, nil
}

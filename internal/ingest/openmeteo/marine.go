package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var MarineBaseURL = "https://marine-api.open-meteo.com/v1/marine"

const userAgent = "ftp-surf/0.1 (joeltcook93@gmail.com)"

type MarineRecord struct {
	Time        time.Time
	SwellHFt    *float64
	SwellPS     *float64
	SwellDirDeg *float64
	WseaHFt     *float64
	WseaPS      *float64
	WseaDirDeg  *float64
}

type marinePayload struct {
	Hourly struct {
		Time               []string   `json:"time"`
		SwellWaveHeight    []*float64 `json:"swell_wave_height"`
		SwellWavePeriod    []*float64 `json:"swell_wave_period"`
		SwellWaveDirection []*float64 `json:"swell_wave_direction"`
		WindWaveHeight     []*float64 `json:"wind_wave_height"`
		WindWavePeriod     []*float64 `json:"wind_wave_period"`
		WindWaveDirection  []*float64 `json:"wind_wave_direction"`
	} `json:"hourly"`
}

// FetchMarineForecast pulls 7 days of hourly swell/wind-sea for the given point.
func FetchMarineForecast(ctx context.Context, client *http.Client, lat, lon float64) ([]MarineRecord, error) {
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("hourly", "swell_wave_height,swell_wave_period,swell_wave_direction,wind_wave_height,wind_wave_period,wind_wave_direction")
	q.Set("length_unit", "imperial")
	q.Set("forecast_days", "7")
	q.Set("timezone", "GMT")

	body, err := httpGet(ctx, client, MarineBaseURL+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	return ParseMarineForecast(body)
}

func ParseMarineForecast(body []byte) ([]MarineRecord, error) {
	var p marinePayload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("openmeteo marine decode: %w", err)
	}
	n := len(p.Hourly.Time)
	out := make([]MarineRecord, 0, n)
	for i, ts := range p.Hourly.Time {
		t, err := time.ParseInLocation("2006-01-02T15:04", ts, time.UTC)
		if err != nil {
			continue
		}
		rec := MarineRecord{Time: t}
		if i < len(p.Hourly.SwellWaveHeight) {
			rec.SwellHFt = p.Hourly.SwellWaveHeight[i]
		}
		if i < len(p.Hourly.SwellWavePeriod) {
			rec.SwellPS = p.Hourly.SwellWavePeriod[i]
		}
		if i < len(p.Hourly.SwellWaveDirection) {
			rec.SwellDirDeg = p.Hourly.SwellWaveDirection[i]
		}
		if i < len(p.Hourly.WindWaveHeight) {
			rec.WseaHFt = p.Hourly.WindWaveHeight[i]
		}
		if i < len(p.Hourly.WindWavePeriod) {
			rec.WseaPS = p.Hourly.WindWavePeriod[i]
		}
		if i < len(p.Hourly.WindWaveDirection) {
			rec.WseaDirDeg = p.Hourly.WindWaveDirection[i]
		}
		out = append(out, rec)
	}
	return out, nil
}

func httpGet(ctx context.Context, client *http.Client, u string) ([]byte, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openmeteo %s: status %d", u, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

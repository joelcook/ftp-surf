package coops

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var BaseURL = "https://api.tidesandcurrents.noaa.gov/api/prod/datagetter"

const userAgent = "ftp-surf/0.1 (joeltcook93@gmail.com)"

type TidePrediction struct {
	Station string
	Time    time.Time
	Kind    string // "H" or "L"
	LevelFt float64
	Datum   string
}

type predictionsPayload struct {
	Predictions []struct {
		T    string `json:"t"`
		V    string `json:"v"`
		Type string `json:"type"`
	} `json:"predictions"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// FetchHiLoPredictions pulls 7 days of H/L predictions for the given station.
func FetchHiLoPredictions(ctx context.Context, client *http.Client, station string, datum string) ([]TidePrediction, error) {
	today := time.Now().UTC().Format("20060102")
	q := url.Values{}
	q.Set("product", "predictions")
	q.Set("station", station)
	q.Set("datum", datum)
	q.Set("units", "english")
	q.Set("interval", "hilo")
	q.Set("begin_date", today)
	q.Set("range", "168")
	q.Set("format", "json")
	q.Set("time_zone", "gmt")
	q.Set("application", "ftp-surf")

	body, err := httpGet(ctx, client, BaseURL+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	return ParseHiLoPredictions(body, station, datum)
}

func ParseHiLoPredictions(body []byte, station, datum string) ([]TidePrediction, error) {
	var p predictionsPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("coops decode: %w", err)
	}
	if p.Error != nil {
		return nil, fmt.Errorf("coops api: %s", p.Error.Message)
	}
	out := make([]TidePrediction, 0, len(p.Predictions))
	for _, row := range p.Predictions {
		ts, err := time.ParseInLocation("2006-01-02 15:04", row.T, time.UTC)
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(row.V, 64)
		if err != nil {
			continue
		}
		out = append(out, TidePrediction{
			Station: station,
			Time:    ts,
			Kind:    row.Type,
			LevelFt: v,
			Datum:   datum,
		})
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
		return nil, fmt.Errorf("coops %s: status %d", u, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

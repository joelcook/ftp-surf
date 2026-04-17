package api

import (
	"context"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/clock"
	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/ingest/nws"
	"github.com/joeltcook93/ftp-surf/internal/local"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

type nowResponse struct {
	Current          *Hour              `json:"current,omitempty"`
	BestWindows      []Window           `json:"best_windows"`
	Health           []SourceHealthJSON `json:"health"`
	ComputedAtMinAgo int                `json:"computed_at_min_ago"`
	BarState         *BarState          `json:"bar_state,omitempty"`
	HasForecast      bool               `json:"has_forecast"`
}

func (s *Server) handleNow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx := r.Context()
	floor := clock.FloorHour(time.Now().UTC())

	resp := nowResponse{BestWindows: []Window{}, Health: []SourceHealthJSON{}}

	cur, ok, err := s.DB.NearestForecastHour(ctx, floor)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	alerts, _ := s.DB.ActiveNWSAlerts(ctx, floor, floor.Add(forecast.HorizonHours*time.Hour))

	if ok {
		h := toHour(cur)
		applyLightning(&h, alerts)
		resp.Current = &h
		resp.HasForecast = true
		resp.ComputedAtMinAgo = int(time.Since(cur.ComputedAt).Minutes())
	}

	week, err := s.DB.ForecastHourlyBetween(ctx, floor.Unix(), floor.Add(forecast.HorizonHours*time.Hour).Unix())
	if err == nil {
		resp.BestWindows = bestWindows(week, 3)
	}

	resp.Health = loadHealth(ctx, s.DB)

	if obs, err := s.DB.LatestBarState(ctx); err == nil {
		bs := BarState{Kind: obs.State, Source: obs.Source, ObservedAt: obs.ObservedAt}
		if obs.Reason.Valid {
			bs.Reason = obs.Reason.String
		}
		resp.BarState = &bs
	}

	writeJSON(w, http.StatusOK, resp)
}

type forecastResponse struct {
	Hours         []Hour    `json:"hours"`
	ComputedAt    time.Time `json:"computed_at"`
	CoeffsVersion string    `json:"coeffs_version"`
}

func (s *Server) handleForecast(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx := r.Context()
	hoursWanted := forecast.HorizonHours
	if q := r.URL.Query().Get("hours"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= forecast.HorizonHours {
			hoursWanted = n
		}
	}
	start := clock.FloorHour(time.Now().UTC())
	end := start.Add(time.Duration(hoursWanted) * time.Hour)
	rows, err := s.DB.ForecastHourlyBetween(ctx, start.Unix(), end.Unix())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	alerts, _ := s.DB.ActiveNWSAlerts(ctx, start, end)
	resp := forecastResponse{Hours: make([]Hour, 0, len(rows))}
	for _, h := range rows {
		hr := toHour(h)
		applyLightning(&hr, alerts)
		resp.Hours = append(resp.Hours, hr)
		if h.ComputedAt.After(resp.ComputedAt) {
			resp.ComputedAt = h.ComputedAt
			resp.CoeffsVersion = h.CoeffsVersion
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// applyLightning picks the highest-severity alert whose [onset, expires]
// overlaps the hour's [ts, ts+1h] and writes it onto h. Warnings win over
// watches; among same-severity, the earliest expiry wins (most specific /
// imminent). Empty alerts list → no-op.
func applyLightning(h *Hour, alerts []nws.Alert) {
	if len(alerts) == 0 {
		return
	}
	hourStart := h.Ts
	hourEnd := hourStart.Add(time.Hour)
	for _, a := range alerts {
		onset := a.Onset
		if onset.IsZero() {
			onset = a.Expires.Add(-time.Hour) // treat as 1h leading window
		}
		if onset.Before(hourEnd) && a.Expires.After(hourStart) {
			risk := nws.Risk(a.Event)
			if risk == "warning" || (risk == "watch" && h.LightningRisk == "") {
				h.LightningRisk = risk
				h.LightningEvent = a.Event
			}
		}
	}
}

func toHour(h store.ForecastHour) Hour {
	return Hour{
		Ts:            h.Ts,
		ComputedAt:    h.ComputedAt,
		CoeffsVersion: h.CoeffsVersion,
		Score:         h.Score,
		Generic:       h.Generic,
		Label:         scoring.Label(h.Score),
		Base:          h.Base,
		Jetty:         h.Jetty,
		Tide:          h.Tide,
		Wind:          h.Wind,
		Shadow:        h.Shadow,
		Bar:           h.Bar,
		WindKt:        h.WindKt,
		WindDir:       h.WindDir,
		TideFt:        h.TideFt,
		SwellHFt:      h.SwellHFt,
		SwellPS:       h.SwellPS,
		SwellDirDeg:   h.SwellDirDeg,
		Reasoning:     h.Reasoning,
		ParkAccess:    local.ParkAccess(h.Ts),
	}
}

// bestWindows mirrors internal/web's bestWindows — percentile-threshold runs
// of contiguous hours that clear the top-25% bar or score 20+.
func bestWindows(hours []store.ForecastHour, top int) []Window {
	if len(hours) == 0 {
		return []Window{}
	}
	scores := make([]int, len(hours))
	for i, h := range hours {
		scores[i] = h.Score
	}
	threshold := percentile(scores, 0.75)
	if threshold < 20 {
		threshold = 20
	}
	var out []Window
	i := 0
	for i < len(hours) {
		if hours[i].Score < threshold {
			i++
			continue
		}
		j := i
		sum, peak := 0, 0
		for j < len(hours) && hours[j].Score >= threshold {
			sum += hours[j].Score
			if hours[j].Score > peak {
				peak = hours[j].Score
			}
			j++
		}
		n := j - i
		out = append(out, Window{
			Start: hours[i].Ts,
			End:   hours[j-1].Ts.Add(time.Hour),
			Hours: n,
			Peak:  peak,
			Avg:   int(math.Round(float64(sum) / float64(n))),
		})
		i = j
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Peak != out[b].Peak {
			return out[a].Peak > out[b].Peak
		}
		return out[a].Start.Before(out[b].Start)
	})
	if len(out) > top {
		out = out[:top]
	}
	if out == nil {
		return []Window{}
	}
	return out
}

func percentile(xs []int, p float64) int {
	if len(xs) == 0 {
		return 0
	}
	cp := make([]int, len(xs))
	copy(cp, xs)
	sort.Ints(cp)
	idx := int(float64(len(cp)-1) * p)
	return cp[idx]
}

func loadHealth(ctx context.Context, db *store.DB) []SourceHealthJSON {
	rows, err := db.ListIngestHealth(ctx)
	if err != nil {
		return []SourceHealthJSON{}
	}
	out := make([]SourceHealthJSON, 0, len(rows))
	for _, row := range rows {
		entry := SourceHealthJSON{Source: row.Source}
		if !row.LastOkAt.IsZero() {
			t := row.LastOkAt
			entry.LastOkAt = &t
			entry.AgeMin = int(time.Since(row.LastOkAt).Minutes())
			entry.Fresh = time.Since(row.LastOkAt) < 2*time.Hour
		}
		if row.LastError.Valid {
			entry.LastErr = row.LastError.String
		}
		out = append(out, entry)
	}
	return out
}

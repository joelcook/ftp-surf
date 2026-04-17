// Package web serves the HTMX-progressive UI. Three screens — now, forecast,
// sessions — all rendered from forecast_hourly + sessions. No client build step;
// Tailwind/HTMX/Alpine arrive via CDN, suitable for dev and a first deploy.
package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/bandit"
	"github.com/joeltcook93/ftp-surf/internal/clock"
	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/ingest/nws"
	"github.com/joeltcook93/ftp-surf/internal/local"
	"github.com/joeltcook93/ftp-surf/internal/push"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
	"github.com/joeltcook93/ftp-surf/internal/tide"
)

// peakArms is the action space for the peak-recommendation bandit. Must match
// the sessions.peak values used in parseSessionForm and the <select> options.
var peakArms = []string{"first", "second", "third", "ok_signs", "other"}

// minContextPulls is the threshold for trusting a conditioned context over the
// marginal prior. Under this we fall back to context_key="".
const minContextPulls = 3

//go:embed templates/*.html templates/partials/*.html
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

type Server struct {
	DB           *store.DB
	Forecast     forecast.Config
	SurflineSpot string // empty disables Surfline comparison on the UI
	Push         *push.Scheduler // nil when APNs is not configured; /push/* endpoints gate on this
	pages        map[string]*template.Template
}

// pages lists every top-level template file. Each is parsed into its own clone
// of the shared base+partials set so their {{define "content"}} blocks don't
// collide inside one template namespace.
var pageFiles = []string{
	"index.html",
	"forecast.html",
	"sessions.html",
}

func New(db *store.DB, fcfg forecast.Config, surflineSpot string) (*Server, error) {
	s := &Server{DB: db, Forecast: fcfg, SurflineSpot: surflineSpot}
	pages, err := parseTemplates()
	if err != nil {
		return nil, err
	}
	s.pages = pages
	return s, nil
}

func funcs() template.FuncMap {
	return template.FuncMap{
		"local":      func(t time.Time) time.Time { return clock.Local(t) },
		"fmtLocal":   func(t time.Time, layout string) string { return clock.Local(t).Format(layout) },
		"label":      scoring.Label,
		"pct":        func(f float64) int { return int(math.Round(f * 100)) },
		"scoreColor": scoreColor,
		"deltaClass": deltaClass,
		"cardinal":   cardinal,
		"isRecentOk": func(t time.Time) bool { return !t.IsZero() && time.Since(t) < 2*time.Hour },
		"sub":        func(a, b int) int { return a - b },
		"signed":     signedStr,
		"deltaColor": deltaColor,
		"factorTone": factorTone,
		"fmt1":       func(f float64) string { return fmt.Sprintf("%.1f", f) },
		"fmt0":       func(f float64) string { return fmt.Sprintf("%.0f", f) },
		"hours24":    func() []int { r := make([]int, 24); for i := range r { r[i] = i }; return r },
		"hourLabel":  hourLabel,
		"sfLabel":    surflineLabel,
		"sfColor":    surflineColor,
		"sfApprox":   surflineApprox,
		"parkAccess":     local.ParkAccess,
		"lightningColor": lightningColor,
		"stars":          starsOf,
		"iter":           func(n int) []int { r := make([]int, n); for i := range r { r[i] = i }; return r },
		"json":           jsonEncode,
		"arrowDeg":       arrowDeg,
		"cardinalTo":     cardinalTo,
	}
}

// arrowDeg converts a meteorological "direction from" heading into the CSS
// rotation needed to point a base-north (up) arrow in the direction the flow
// is *going*. A W wind (dir=270) blows toward the east, so the arrow should
// rotate 90° clockwise from north → result 90.
func arrowDeg(dir float64) int {
	out := int(dir) + 180
	return ((out % 360) + 360) % 360
}

// cardinalTo flips a meteorological "from" direction into a cardinal describing
// where the flow is *going*. Used in tooltips so "Wind 270° (from W)" reads
// as "blowing E".
func cardinalTo(dir float64) string {
	goTo := dir + 180
	for goTo >= 360 {
		goTo -= 360
	}
	for goTo < 0 {
		goTo += 360
	}
	return cardinal(goTo)
}

// starsOf maps the 0-100 score onto a 0-5 star bucket aligned with
// scoring.Label — Flat=0, Ankle slappers=1, Small but clean / Small & fun=2,
// Solid fun=3, Pumping=4, Firing/Epic=5. The public dashboard uses stars as
// the headline metric; expert view reveals the numeric score.
func starsOf(score int) int {
	switch {
	case score < 15:
		return 0
	case score < 30:
		return 1
	case score < 50:
		return 2
	case score < 65:
		return 3
	case score < 80:
		return 4
	}
	return 5
}

// jsonEncode renders any value as raw JS inside a <script> block. Used to
// hand the full forecast payload to Alpine without an extra network round-trip.
func jsonEncode(v any) template.JS {
	b, err := json.Marshal(v)
	if err != nil {
		return template.JS("null")
	}
	return template.JS(b)
}

// buildLightningMap asks the DB for alerts touching [from, to] and folds
// them into a lookup keyed by each overlapping hour's Unix ts. Empty map
// when no alerts are active — template code can `{{index .Lightning ...}}`
// and get a zero-value cell with empty Risk.
func buildLightningMap(ctx context.Context, db *store.DB, from, to time.Time) map[int64]lightningCell {
	alerts, err := db.ActiveNWSAlerts(ctx, from, to)
	if err != nil || len(alerts) == 0 {
		return nil
	}
	out := make(map[int64]lightningCell)
	for t := from; t.Before(to); t = t.Add(time.Hour) {
		cell := lightningCell{}
		hourEnd := t.Add(time.Hour)
		for _, a := range alerts {
			onset := a.Onset
			if onset.IsZero() {
				onset = a.Expires.Add(-time.Hour)
			}
			if onset.Before(hourEnd) && a.Expires.After(t) {
				risk := nws.Risk(a.Event)
				if risk == "warning" || (risk == "watch" && cell.Risk == "") {
					cell.Risk = risk
					cell.Event = a.Event
				}
			}
		}
		if cell.Risk != "" {
			out[t.Unix()] = cell
		}
	}
	return out
}

// lightningColor returns a Tailwind chip palette for the risk level. Watch
// is amber (possible), warning is rose (occurring/imminent).
func lightningColor(risk string) string {
	switch risk {
	case "watch":
		return "bg-amber-100 text-amber-900 dark:bg-amber-900/40 dark:text-amber-200"
	case "warning":
		return "bg-rose-100 text-rose-900 dark:bg-rose-900/40 dark:text-rose-200"
	}
	return ""
}

// surflineLabel turns the SCREAMING_CASE key into a human label.
func surflineLabel(key string) string {
	switch key {
	case "FLAT":
		return "Flat"
	case "POOR":
		return "Poor"
	case "POOR_TO_FAIR":
		return "Poor → Fair"
	case "FAIR":
		return "Fair"
	case "FAIR_TO_GOOD":
		return "Fair → Good"
	case "GOOD":
		return "Good"
	case "GOOD_TO_EPIC":
		return "Good → Epic"
	case "EPIC":
		return "Epic"
	}
	return key
}

// surflineColor assigns a Tailwind class per Surfline tier, roughly matched
// to our own score color buckets so the UI reads comparably.
func surflineColor(key string) string {
	switch key {
	case "FLAT", "POOR":
		return "bg-slate-200 text-slate-700 dark:bg-slate-700 dark:text-slate-300"
	case "POOR_TO_FAIR":
		return "bg-slate-300 text-slate-800 dark:bg-slate-600 dark:text-slate-100"
	case "FAIR":
		return "bg-sky-200 text-sky-900 dark:bg-sky-800 dark:text-sky-100"
	case "FAIR_TO_GOOD":
		return "bg-cyan-300 text-cyan-950 dark:bg-cyan-700 dark:text-cyan-50"
	case "GOOD":
		return "bg-emerald-400 text-emerald-950 dark:bg-emerald-700 dark:text-emerald-50"
	case "GOOD_TO_EPIC":
		return "bg-amber-500 text-white"
	case "EPIC":
		return "bg-rose-600 text-white"
	}
	return "bg-slate-200 text-slate-700"
}

// surflineApprox maps a Surfline key to a rough 0-100 score on our scale,
// used only for delta visuals (how far our local call is from theirs). It is
// NOT a ground truth — Surfline's scale is ordinal; this is just display aid.
func surflineApprox(key string) int {
	switch key {
	case "FLAT":
		return 2
	case "POOR":
		return 8
	case "POOR_TO_FAIR":
		return 20
	case "FAIR":
		return 35
	case "FAIR_TO_GOOD":
		return 50
	case "GOOD":
		return 65
	case "GOOD_TO_EPIC":
		return 80
	case "EPIC":
		return 95
	}
	return 0
}

// hourLabel is the compact header for a 0-23 column: 12a, 3a, 6a, 9a, 12p ...
func hourLabel(h int) string {
	switch h % 12 {
	case 0:
		if h == 0 || h == 12 {
			if h == 0 {
				return "12a"
			}
			return "12p"
		}
	}
	suf := "a"
	if h >= 12 {
		suf = "p"
	}
	hh := h % 12
	if hh == 0 {
		hh = 12
	}
	return strconv.Itoa(hh) + suf
}

func parseTemplates() (map[string]*template.Template, error) {
	base, err := template.New("base-set").Funcs(funcs()).ParseFS(
		templatesFS,
		"templates/base.html",
		"templates/partials/*.html",
	)
	if err != nil {
		return nil, fmt.Errorf("parse base: %w", err)
	}
	out := map[string]*template.Template{}
	for _, name := range pageFiles {
		clone, err := base.Clone()
		if err != nil {
			return nil, fmt.Errorf("clone for %s: %w", name, err)
		}
		t, err := clone.ParseFS(templatesFS, "templates/"+name)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		out[name] = t
	}
	return out, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	staticSub, _ := fs.Sub(staticFS, "static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/forecast", s.handleForecast)
	mux.HandleFunc("/sessions", s.handleSessions)
	mux.HandleFunc("/sessions/new", s.handleSessionCreate)
	mux.HandleFunc("/push/register", s.handlePushRegister)
	mux.HandleFunc("/push/test", s.handlePushTest)
	mux.HandleFunc("/", s.handleIndex)
	return mux
}

// ---------- handlers ----------

// SurflineCell is the joined rating + surf height for a single hour,
// attached to views by ts so templates can show Surfline alongside Local.
type SurflineCell struct {
	Key    string  // POOR..EPIC
	Value  float64 // 0..10
	MinFt  float64
	MaxFt  float64
	Plus   bool
	Human  string
}

type indexView struct {
	Now            time.Time
	HasForecast    bool
	Current        store.ForecastHour
	CurrentJSON    hourJSON // enriched current-hour shape (stars, labels, etc.)
	Next24         []store.ForecastHour
	BestWindows    []window
	Health         []store.SourceHealth
	ComputedAgoMin int
	Surfline       map[int64]SurflineCell
	CurrentSL      SurflineCell // convenience: Surfline for the Current hour
	HasSurfline    bool
	Lightning      map[int64]lightningCell // risk + event keyed by hour Unix
	CurrentLit     lightningCell           // for .Current
	Days           []dayGroup              // first 3 days of the horizon (Today + 2)
	HoursPayload   []hourJSON              // all 7-day hours, consumed by the Alpine drawer
	Tide           tideContext             // previous L, current interpolated level, next H
}

// tideContext gives the hero the three things a surfer actually wants from
// the tide chart at a glance: where we just came from (the last low), where
// we are now (interpolated level + trend), and where we're headed (next high).
// Ok=false when we don't have enough H/L predictions bracketing `at` to
// resolve any of these.
type tideContext struct {
	Ok         bool
	PrevLow    tide.Extreme
	NextHigh   tide.Extreme
	CurLevelFt float64
	Trend      string // "rising" | "falling" | "slack"
}

// resolveTideContext pulls H/L predictions in a window around `at` and picks
// off the most recent L before it plus the first H after it. An 18-hour
// window each side covers semidiurnal patterns (~12h between same-kind
// extremes) with margin.
func resolveTideContext(ctx context.Context, db *store.DB, at time.Time) tideContext {
	const windowSecs = int64(18 * 60 * 60)
	xs, err := db.TideExtremesBetween(ctx, at.Add(-18*time.Hour).Unix(), at.Add(18*time.Hour).Unix(), windowSecs)
	if err != nil || len(xs) < 2 {
		return tideContext{}
	}
	var out tideContext
	for _, e := range xs {
		if e.Time.Before(at) && e.Kind == "L" {
			out.PrevLow = e
		}
	}
	for _, e := range xs {
		if !e.Time.Before(at) && e.Kind == "H" {
			out.NextHigh = e
			break
		}
	}
	if out.PrevLow.Time.IsZero() || out.NextHigh.Time.IsZero() {
		return tideContext{}
	}
	if lvl, tr, ok := tide.Interpolate(at, xs); ok {
		out.CurLevelFt = lvl
		out.Trend = string(tr)
	}
	out.Ok = true
	return out
}

// lightningCell is the per-hour projection of an overlapping NWS alert.
// Empty Risk means no active alert touches this hour.
type lightningCell struct {
	Risk  string // "" | "watch" | "warning"
	Event string // e.g. "Severe Thunderstorm Warning"
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	now := time.Now().UTC()
	floor := clock.FloorHour(now)
	view := indexView{Now: now}

	cur, ok, err := s.DB.NearestForecastHour(ctx, floor)
	if err != nil {
		httpErr(w, err)
		return
	}
	view.HasForecast = ok
	if ok {
		view.Current = cur
		view.ComputedAgoMin = int(time.Since(cur.ComputedAt).Minutes())
	}

	horizon := floor.Add(24 * time.Hour)
	hours, err := s.DB.ForecastHourlyBetween(ctx, floor.Unix(), horizon.Unix())
	if err != nil {
		httpErr(w, err)
		return
	}
	view.Next24 = hours

	// Day cards show the full calendar day, so widen the lower bound to local
	// midnight. Best-window detection below still looks forward from now.
	dayStart := clock.StartOfLocalDay(floor)
	if dayStart.After(floor) {
		dayStart = floor
	}
	week, err := s.DB.ForecastHourlyBetween(ctx, dayStart.Unix(), floor.Add(forecast.HorizonHours*time.Hour).Unix())
	if err == nil {
		view.BestWindows = bestWindows(filterFromFloor(week, floor), 3)
	}

	view.Health, _ = s.DB.ListIngestHealth(ctx)

	weekEnd := floor.Add(forecast.HorizonHours * time.Hour)
	view.Surfline = s.surflineByHour(ctx, floor.Unix(), weekEnd.Unix())
	view.HasSurfline = len(view.Surfline) > 0
	if view.HasSurfline && view.HasForecast {
		if cell, ok := view.Surfline[view.Current.Ts.Unix()]; ok {
			view.CurrentSL = cell
		}
	}

	view.Lightning = buildLightningMap(ctx, s.DB, floor, floor.Add(forecast.HorizonHours*time.Hour))
	if view.HasForecast {
		view.CurrentLit = view.Lightning[view.Current.Ts.Unix()]
		view.CurrentJSON = toHourJSON(view.Current, view.CurrentSL, view.CurrentLit)
		view.Tide = resolveTideContext(ctx, s.DB, now)
	}

	// Enriched day cards + full payload for the Alpine drawer. Uses the week's
	// forecast — the index shows the first 3 days, the drawer can address all.
	if week != nil {
		days := enrichDays(groupByLocalDay(week), time.Now().UTC(), view.Surfline, view.Lightning)
		if len(days) > 3 {
			view.Days = days[:3]
		} else {
			view.Days = days
		}
		view.HoursPayload = buildHoursPayload(week, view.Surfline, view.Lightning)
	}

	s.render(w, "index.html", view)
}

type forecastView struct {
	Days         []dayGroup
	BestWindows  []window
	Health       []store.SourceHealth
	HasForecast  bool
	Surfline     map[int64]SurflineCell
	HasSurfline  bool
	Lightning    map[int64]lightningCell
	HoursPayload []hourJSON // all 7-day hours, consumed by the Alpine drawer
}

type dayGroup struct {
	Local      time.Time
	DayLabel   string               // "Today" | "Tomorrow" | "Friday"
	DateLabel  string               // "4/17"
	PeakScore  int                  // max score across the day
	PeakLabel  string               // scoring.Label of PeakScore
	Stars      int                  // 0-5 derived from PeakScore
	SwellRange string               // "3-5ft" or "4ft"
	Hours      []store.ForecastHour // length 24; empty slots hold zero-value (Ts.IsZero())
	Key3hr     []hourJSON           // 4 picks at 9am/12pm/3pm/6pm local
}

// hourJSON is the enriched per-hour payload served to the Alpine drawer and
// rendered inline in the day cards. Mirrors roughly api.Hour but formats a few
// fields for direct display (labels, stars, chip text) so the client layer
// stays dumb.
type hourJSON struct {
	Ts             int64        `json:"ts"`
	TsLabel        string       `json:"ts_label"`  // "Mon 3:00 PM"
	HourLabel      string       `json:"hour_label"` // "3 PM"
	Score          int          `json:"score"`
	Label          string       `json:"label"`
	Stars          int          `json:"stars"`
	Generic        int          `json:"generic"`
	Surfline       string       `json:"surfline,omitempty"`
	SurflineLabel  string       `json:"surfline_label,omitempty"`
	SurflineApprox int          `json:"surfline_approx,omitempty"`
	SwellLabel     string       `json:"swell_label"`
	SwellHFt       float64      `json:"swell_h_ft"`
	SwellPS        float64      `json:"swell_p_s"`
	SwellDirDeg    float64      `json:"swell_dir_deg"`
	WindLabel      string       `json:"wind_label"`
	WindKt         float64      `json:"wind_kt"`
	WindDirDeg     float64      `json:"wind_dir_deg"`
	TideLabel      string       `json:"tide_label"`
	TideFt         float64      `json:"tide_ft"`
	ParkAccess     string       `json:"park_access"`
	LightningRisk  string       `json:"lightning_risk,omitempty"`
	LightningEvent string       `json:"lightning_event,omitempty"`
	Factors        []factorJSON `json:"factors"`
	Reasoning      []string     `json:"reasoning,omitempty"`
	IsNow          bool         `json:"is_now,omitempty"`
	IsPast         bool         `json:"is_past,omitempty"`
	Placeholder    bool         `json:"placeholder,omitempty"`
}

type factorJSON struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Tone  string  `json:"tone"` // "up" | "down" | "neutral"
	Pct   int     `json:"pct"`  // 0-100 for progress-bar fill
}

// toHourJSON renders a forecast row into the display-ready payload. Passing
// zero-value sl / lit is fine — the relevant fields come out empty.
func toHourJSON(h store.ForecastHour, sl SurflineCell, lit lightningCell) hourJSON {
	loc := clock.Local(h.Ts)
	out := hourJSON{
		Ts:             h.Ts.Unix(),
		TsLabel:        loc.Format("Mon 3:04 PM"),
		HourLabel:      loc.Format("3 PM"),
		Score:          h.Score,
		Label:          scoring.Label(h.Score),
		Stars:          starsOf(h.Score),
		Generic:        h.Generic,
		SwellHFt:       h.SwellHFt,
		SwellPS:        h.SwellPS,
		SwellDirDeg:    h.SwellDirDeg,
		SwellLabel:     fmt.Sprintf("%.1fft @ %.0fs %s", h.SwellHFt, h.SwellPS, cardinal(h.SwellDirDeg)),
		WindLabel:      fmt.Sprintf("%.0fkt %s", h.WindKt, cardinal(h.WindDir)),
		WindKt:         h.WindKt,
		WindDirDeg:     h.WindDir,
		TideLabel:      fmt.Sprintf("%.1fft", h.TideFt),
		TideFt:         h.TideFt,
		ParkAccess:     local.ParkAccess(h.Ts),
		LightningRisk:  lit.Risk,
		LightningEvent: lit.Event,
		Reasoning:      h.Reasoning,
		Factors: []factorJSON{
			{"Base", h.Base, tone01(h.Base / 100), int(math.Round(h.Base))},
			{"Jetty", h.Jetty, toneFactor(h.Jetty), int(math.Round(h.Jetty * 100))},
			{"Tide", h.Tide, toneFactor(h.Tide), int(math.Round(h.Tide * 100))},
			{"Wind", h.Wind, toneFactor(h.Wind), int(math.Round(h.Wind * 100))},
			{"Shadow", h.Shadow, toneFactor(h.Shadow), int(math.Round(h.Shadow * 100))},
			{"Bar", h.Bar, toneFactor(h.Bar), int(math.Round(h.Bar * 100))},
		},
	}
	if sl.Key != "" {
		out.Surfline = sl.Key
		out.SurflineLabel = surflineLabel(sl.Key)
		out.SurflineApprox = surflineApprox(sl.Key)
	}
	return out
}

func toneFactor(f float64) string {
	if f >= 1.05 {
		return "up"
	}
	if f <= 0.85 {
		return "down"
	}
	return "neutral"
}

func tone01(f float64) string {
	if f >= 0.7 {
		return "up"
	}
	if f <= 0.3 {
		return "down"
	}
	return "neutral"
}

// dayLabel returns "Today", "Tomorrow", or the weekday name relative to now.
func dayLabel(day, now time.Time) string {
	loc := day.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	d := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	switch d.Sub(today) / (24 * time.Hour) {
	case 0:
		return "Today"
	case 1:
		return "Tomorrow"
	}
	return d.Format("Monday")
}

// swellRangeLabel returns "3-5ft" when min<max, else "4ft".
func swellRangeLabel(hours []store.ForecastHour) string {
	minV, maxV := math.Inf(1), math.Inf(-1)
	for _, h := range hours {
		if h.Ts.IsZero() || h.SwellHFt <= 0 {
			continue
		}
		if h.SwellHFt < minV {
			minV = h.SwellHFt
		}
		if h.SwellHFt > maxV {
			maxV = h.SwellHFt
		}
	}
	if math.IsInf(minV, 1) {
		return ""
	}
	lo := int(math.Round(minV))
	hi := int(math.Round(maxV))
	if lo == hi {
		return fmt.Sprintf("%dft", lo)
	}
	return fmt.Sprintf("%d-%dft", lo, hi)
}

// keyHours always returns 4 entries for 9am/12pm/3pm/6pm local. Entries for
// past hours today (no forecast in DB) become placeholders so the template
// can dim them; the current 3-hour bucket is flagged IsNow for highlighting.
func keyHours(day dayGroup, now time.Time, sl map[int64]SurflineCell, lit map[int64]lightningCell) []hourJSON {
	targets := []int{9, 12, 15, 18}
	out := make([]hourJSON, 0, len(targets))
	nowLocal := clock.Local(now)
	sameDay := day.Local.Year() == nowLocal.Year() && day.Local.YearDay() == nowLocal.YearDay()
	curHour := -1
	if sameDay {
		curHour = nowLocal.Hour()
	}
	for _, h := range targets {
		row := day.Hours[h]
		if row.Ts.IsZero() {
			label := time.Date(2000, 1, 1, h, 0, 0, 0, time.Local).Format("3 PM")
			out = append(out, hourJSON{
				HourLabel:   label,
				Placeholder: true,
				IsPast:      sameDay && h < curHour,
			})
			continue
		}
		hj := toHourJSON(row, sl[row.Ts.Unix()], lit[row.Ts.Unix()])
		if sameDay && h <= curHour && curHour < h+3 {
			hj.IsNow = true
		}
		out = append(out, hj)
	}
	return out
}

func (s *Server) handleForecast(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	floor := clock.FloorHour(time.Now().UTC())
	// Day cards on /forecast need today's past hours too; widen the lower bound.
	start := clock.StartOfLocalDay(floor)
	if start.After(floor) {
		start = floor
	}
	end := floor.Add(forecast.HorizonHours * time.Hour)
	hours, err := s.DB.ForecastHourlyBetween(ctx, start.Unix(), end.Unix())
	if err != nil {
		httpErr(w, err)
		return
	}
	view := forecastView{HasForecast: len(hours) > 0}
	view.Health, _ = s.DB.ListIngestHealth(ctx)
	view.Surfline = s.surflineByHour(ctx, start.Unix(), end.Unix())
	view.HasSurfline = len(view.Surfline) > 0
	view.Lightning = buildLightningMap(ctx, s.DB, start, end)
	if view.HasForecast {
		view.Days = enrichDays(groupByLocalDay(hours), time.Now().UTC(), view.Surfline, view.Lightning)
		view.BestWindows = bestWindows(filterFromFloor(hours, floor), 5)
		view.HoursPayload = buildHoursPayload(hours, view.Surfline, view.Lightning)
	}
	s.render(w, "forecast.html", view)
}

// filterFromFloor returns only the hours at or after floor. Used so
// best-window detection keeps its forward-looking semantics even though
// the day-card query now includes past hours of today.
func filterFromFloor(hours []store.ForecastHour, floor time.Time) []store.ForecastHour {
	out := make([]store.ForecastHour, 0, len(hours))
	for _, h := range hours {
		if !h.Ts.Before(floor) {
			out = append(out, h)
		}
	}
	return out
}

type sessionsView struct {
	Sessions []sessionRow
	Form     sessionForm
	Health   []store.SourceHealth
}

type sessionRow struct {
	S          store.Session
	LocalStart time.Time
	Delta      int
	Notes      string
}

type sessionForm struct {
	DefaultStart string
	Error        string
	BarStates    []string
	Peaks        []string
	// Peak recommendation from the Thompson-sampling bandit. Empty when no
	// forecast is available to contextualize.
	PeakRec       string
	PeakRecLabel  string
	PeakContext   string
	PeakPullID    int64
	PeakArmStates []peakArmState
	// Auto-inferred bar state from the latest bar_state_obs row (eHydro,
	// storm-reset, or NGDC seed). Empty when the inference pipeline has no data.
	BarStateAuto      string // e.g. "post-bypass"
	BarStateAutoBadge string // e.g. "auto · eHydro 2026-04-08"
}

type peakArmState struct {
	Name  string
	Pulls int
	Mean  float64
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	recent, err := s.DB.ListRecentSessions(ctx, 50)
	if err != nil {
		httpErr(w, err)
		return
	}
	view := sessionsView{
		Sessions: toSessionRows(recent),
		Form:     defaultSessionForm(),
	}
	s.attachPeakRecommendation(ctx, &view.Form)
	s.attachBarStateAuto(ctx, &view.Form)
	view.Health, _ = s.DB.ListIngestHealth(ctx)
	s.render(w, "sessions.html", view)
}

// attachBarStateAuto populates the auto-inferred bar-state fields on the form
// so the template can pre-select the dropdown and render a provenance badge.
// Silent no-op on failure — the form still works, it just won't pre-select.
func (s *Server) attachBarStateAuto(ctx context.Context, f *sessionForm) {
	obs, err := s.DB.LatestBarState(ctx)
	if err != nil {
		return
	}
	f.BarStateAuto = obs.State
	label := strings.ToUpper(obs.Source[:1]) + obs.Source[1:]
	switch obs.Source {
	case "ehydro":
		label = "eHydro"
	case "ngdc":
		label = "NGDC"
	case "storm":
		label = "storm"
	case "manual":
		label = "manual"
	}
	f.BarStateAutoBadge = fmt.Sprintf("auto · %s %s", label, obs.ObservedAt.Format("2006-01-02"))
}

// attachPeakRecommendation fills PeakRec fields on the form using Thompson
// sampling under the current forecast's context. Silent no-op on any failure —
// the form still works without a recommendation.
func (s *Server) attachPeakRecommendation(ctx context.Context, f *sessionForm) {
	cur, ok, err := s.DB.NearestForecastHour(ctx, clock.FloorHour(time.Now().UTC()))
	if err != nil || !ok {
		return
	}
	key := peakContextKey(cur)
	f.PeakContext = key

	// Prefer conditioned context if it has enough pulls, else marginal.
	useKey := key
	if n, _ := s.DB.TotalPulls(ctx, store.ScopePeak, key); n < minContextPulls {
		useKey = ""
	}
	arms, err := s.DB.LoadArms(ctx, store.ScopePeak, useKey, peakArms)
	if err != nil {
		return
	}
	rec := bandit.Sample(arms, nil)
	f.PeakRec = rec.Arm
	f.PeakRecLabel = peakLabel(rec.Arm)
	pullID, err := s.DB.RecordPull(ctx, store.ScopePeak, key, rec.Arm)
	if err == nil {
		f.PeakPullID = pullID
	}

	// For display: show arm state under the marginal context (most data).
	marg, _ := s.DB.LoadArms(ctx, store.ScopePeak, "", peakArms)
	f.PeakArmStates = make([]peakArmState, 0, len(marg))
	for _, a := range marg {
		f.PeakArmStates = append(f.PeakArmStates, peakArmState{
			Name:  a.Name,
			Pulls: a.Pulls,
			Mean:  a.Mean(),
		})
	}
}

// peakContextKey bins the forecast hour into the bandit context triple.
// Reads primary swell, direction, and tide from the forecast row — these are
// already persisted by the scoring pipeline, so there's no re-computation.
func peakContextKey(h store.ForecastHour) string {
	return bandit.ContextKey(
		bandit.SizeBucket(h.SwellHFt),
		bandit.DirSector(h.SwellDirDeg),
		bandit.TideBucket(h.TideFt),
	)
}

func peakLabel(name string) string {
	switch name {
	case "first":
		return "First Peak"
	case "second":
		return "Second Peak"
	case "third":
		return "Third Peak"
	case "ok_signs":
		return "OK Signs"
	case "other":
		return "Other"
	}
	return name
}

func (s *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	draft, err := parseSessionForm(r)
	if err != nil {
		recent, _ := s.DB.ListRecentSessions(ctx, 50)
		health, _ := s.DB.ListIngestHealth(ctx)
		view := sessionsView{
			Sessions: toSessionRows(recent),
			Form:     defaultSessionForm(),
			Health:   health,
		}
		view.Form.Error = err.Error()
		w.WriteHeader(http.StatusBadRequest)
		s.render(w, "sessions.html", view)
		return
	}

	if fh, ok, ferr := s.DB.NearestForecastHour(ctx, draft.SessionStart); ferr == nil && ok {
		in, fb := snapshotFromForecastHour(fh, draft.BarState)
		draft.Inputs = in
		draft.Factors = fb
		draft.CoeffsVersion = fh.CoeffsVersion
		fs := fh.Score
		draft.ForecastScore = &fs
		gs := fh.Generic
		draft.GenericScore = &gs
	} else {
		draft.Inputs = scoring.Inputs{At: draft.SessionStart, BarState: draft.BarState}
		draft.Factors = scoring.FactorBreakdown{}
	}

	sessionID, err := s.DB.InsertSession(ctx, draft)
	if err != nil {
		httpErr(w, err)
		return
	}
	s.recordPeakBanditReward(ctx, r, draft, sessionID)
	// Notification bandit reward: attribute any push_events within ±6h of this
	// session. Silent no-op if no pushes line up or push tables are empty.
	_ = push.AttributeSession(ctx, s.DB, sessionID, draft.SessionStart, draft.Rating)
	http.Redirect(w, r, "/sessions", http.StatusSeeOther)
}

// recordPeakBanditReward updates the peak-recommendation bandit with the
// reward from a freshly-inserted session. Reward = rating/100. Records against
// both the conditioned context and the marginal (empty) context so the
// marginal prior gets stronger data even when the conditioned key is sparse.
// Silent no-op on any failure: session is already saved.
func (s *Server) recordPeakBanditReward(ctx context.Context, r *http.Request, d store.SessionDraft, sessionID int64) {
	if d.Peak == "" {
		return
	}
	reward := float64(d.Rating) / 100.0
	contextKey := strings.TrimSpace(r.FormValue("peak_context"))
	_ = s.DB.RecordReward(ctx, store.ScopePeak, contextKey, d.Peak, reward)
	if contextKey != "" {
		_ = s.DB.RecordReward(ctx, store.ScopePeak, "", d.Peak, reward)
	}
	if pullStr := strings.TrimSpace(r.FormValue("peak_pull_id")); pullStr != "" {
		if pullID, err := strconv.ParseInt(pullStr, 10, 64); err == nil {
			_ = s.DB.AttachPullReward(ctx, pullID, sessionID, d.Peak, reward)
		}
	}
}


type healthJSON struct {
	Now     time.Time             `json:"now"`
	Sources map[string]sourceJSON `json:"sources"`
}

type sourceJSON struct {
	LastOk  *time.Time `json:"last_ok_at,omitempty"`
	AgeMin  int        `json:"age_min"`
	Fresh   bool       `json:"fresh"`
	LastErr string     `json:"last_error,omitempty"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := s.DB.ListIngestHealth(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	out := healthJSON{Now: time.Now().UTC(), Sources: map[string]sourceJSON{}}
	for _, row := range rows {
		entry := sourceJSON{}
		if !row.LastOkAt.IsZero() {
			t := row.LastOkAt
			entry.LastOk = &t
			entry.AgeMin = int(time.Since(row.LastOkAt).Minutes())
			entry.Fresh = time.Since(row.LastOkAt) < 2*time.Hour
		}
		if row.LastError.Valid {
			entry.LastErr = row.LastError.String
		}
		out.Sources[row.Source] = entry
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// surflineByHour returns a map[ts]→SurflineCell for the given range, joined
// from the latest-run rating and surf snapshots. Returns nil when Surfline is
// disabled or no data is present.
func (s *Server) surflineByHour(ctx context.Context, startTs, endTs int64) map[int64]SurflineCell {
	if s.SurflineSpot == "" {
		return nil
	}
	ratingRun, err := s.DB.LatestSurflineRun(ctx, "surfline_rating", s.SurflineSpot)
	if err != nil || ratingRun == 0 {
		return nil
	}
	ratings, err := s.DB.SurflineRatingBetween(ctx, s.SurflineSpot, ratingRun, startTs, endTs)
	if err != nil {
		return nil
	}
	surfRun, _ := s.DB.LatestSurflineRun(ctx, "surfline_surf", s.SurflineSpot)
	var surfs map[int64]store.SurflineSurfRow
	if surfRun > 0 {
		surfs, _ = s.DB.SurflineSurfBetween(ctx, s.SurflineSpot, surfRun, startTs, endTs)
	}
	out := make(map[int64]SurflineCell, len(ratings))
	for ts, r := range ratings {
		cell := SurflineCell{Key: r.Key, Value: r.Value}
		if sf, ok := surfs[ts]; ok {
			cell.MinFt = sf.MinFt
			cell.MaxFt = sf.MaxFt
			cell.Plus = sf.Plus
			cell.Human = sf.Human
		}
		out[ts] = cell
	}
	return out
}

// ---------- helpers ----------

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	t, ok := s.pages[name]
	if !ok {
		httpErr(w, fmt.Errorf("template not found: %s", name))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, name, data); err != nil {
		httpErr(w, err)
	}
}

func httpErr(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

// handlePushRegister upserts (POST) or removes (DELETE) a push token. The
// phone app calls POST on launch with its current device token; DELETE when
// the user turns off notifications. Body: JSON {platform, token, installation_id}.
func (s *Server) handlePushRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body struct {
		Platform       string `json:"platform"`
		Token          string `json:"token"`
		InstallationID string `json:"installation_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	body.Platform = strings.ToLower(strings.TrimSpace(body.Platform))
	body.Token = strings.TrimSpace(body.Token)
	if body.Platform != "apns" && body.Platform != "fcm" {
		http.Error(w, "platform must be apns|fcm", http.StatusBadRequest)
		return
	}
	if body.Token == "" {
		http.Error(w, "token required", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPost:
		if err := s.DB.UpsertPushDevice(ctx, body.Platform, body.Token, body.InstallationID); err != nil {
			httpErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case http.MethodDelete:
		if err := s.DB.DeletePushDevice(ctx, body.Platform, body.Token); err != nil {
			httpErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handlePushTest fires a canned payload to every registered device. Dev-only
// affordance for sanity-checking APNs end-to-end without waiting for the
// bandit to pick "notify". Returns a JSON per-device summary.
func (s *Server) handlePushTest(w http.ResponseWriter, r *http.Request) {
	if s.Push == nil {
		http.Error(w, "push not configured", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	payload := push.Payload{
		Title:    "FTP-Surf test",
		Body:     "If you're reading this on your phone, APNs is wired up.",
		TargetTs: time.Now().UTC(),
	}
	type deviceResult struct {
		ID       int64  `json:"id"`
		Platform string `json:"platform"`
		OK       bool   `json:"ok"`
		Removed  bool   `json:"removed"`
		Reason   string `json:"reason,omitempty"`
	}
	var results []deviceResult
	for platform, sender := range s.Push.Senders {
		devices, err := s.DB.ListPushDevices(ctx, platform)
		if err != nil {
			httpErr(w, err)
			return
		}
		for _, d := range devices {
			res := sender.Send(ctx, d.Token, payload)
			entry := deviceResult{ID: d.ID, Platform: d.Platform, OK: res.OK, Removed: res.RemoveToken, Reason: res.Reason}
			if res.Err != nil {
				entry.Reason = res.Err.Error()
			}
			switch {
			case res.OK:
				_ = s.DB.MarkPushDeviceOK(ctx, d.ID)
			case res.RemoveToken:
				_ = s.DB.DeletePushDevice(ctx, d.Platform, d.Token)
			default:
				_ = s.DB.MarkPushDeviceFailed(ctx, d.ID)
			}
			results = append(results, entry)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"sent": len(results), "results": results})
}

func scoreColor(score int) string {
	switch {
	case score < 8:
		return "bg-slate-200 text-slate-600 dark:bg-slate-700 dark:text-slate-400"
	case score < 20:
		return "bg-slate-300 text-slate-700 dark:bg-slate-600 dark:text-slate-200"
	case score < 35:
		return "bg-sky-200 text-sky-900 dark:bg-sky-800 dark:text-sky-100"
	case score < 50:
		return "bg-cyan-300 text-cyan-950 dark:bg-cyan-700 dark:text-cyan-50"
	case score < 65:
		return "bg-emerald-400 text-emerald-950 dark:bg-emerald-700 dark:text-emerald-50"
	case score < 80:
		return "bg-emerald-500 text-white"
	case score < 92:
		return "bg-amber-500 text-white"
	default:
		return "bg-rose-600 text-white"
	}
}

// deltaClass colors a local-minus-generic delta: green when local >> generic
// (we found something the commercial forecast missed), red when much worse,
// neutral near zero. Drives the "delta" view of the 7-day heatmap.
func deltaClass(n int) string {
	switch {
	case n >= 20:
		return "bg-emerald-600 text-white"
	case n >= 10:
		return "bg-emerald-400 text-emerald-950 dark:bg-emerald-700 dark:text-emerald-50"
	case n >= 3:
		return "bg-emerald-200 text-emerald-900 dark:bg-emerald-800 dark:text-emerald-100"
	case n <= -20:
		return "bg-rose-600 text-white"
	case n <= -10:
		return "bg-rose-400 text-rose-950 dark:bg-rose-700 dark:text-rose-50"
	case n <= -3:
		return "bg-rose-200 text-rose-900 dark:bg-rose-800 dark:text-rose-100"
	}
	return "bg-slate-200 text-slate-700 dark:bg-slate-700 dark:text-slate-300"
}

func factorTone(f float64) string {
	switch {
	case f >= 1.05:
		return "text-emerald-600 dark:text-emerald-400"
	case f <= 0.85:
		return "text-rose-600 dark:text-rose-400"
	}
	return "text-slate-600 dark:text-slate-400"
}

func signedStr(n int) string {
	if n > 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func deltaColor(n int) string {
	switch {
	case n >= 5:
		return "text-emerald-600 dark:text-emerald-400"
	case n <= -5:
		return "text-rose-600 dark:text-rose-400"
	}
	return "text-slate-500 dark:text-slate-400"
}

func cardinal(deg float64) string {
	if deg < 0 || math.IsNaN(deg) {
		return ""
	}
	dirs := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE", "S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	idx := int(math.Mod(math.Floor(deg/22.5+0.5), 16))
	if idx < 0 {
		idx += 16
	}
	return dirs[idx]
}

type window struct {
	Start time.Time
	End   time.Time
	Hours int
	Peak  int
	Avg   int
}

func bestWindows(hours []store.ForecastHour, top int) []window {
	if len(hours) == 0 {
		return nil
	}
	scores := make([]int, len(hours))
	for i, h := range hours {
		scores[i] = h.Score
	}
	threshold := percentile(scores, 0.75)
	if threshold < 20 {
		threshold = 20
	}
	var windows []window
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
		windows = append(windows, window{
			Start: hours[i].Ts,
			End:   hours[j-1].Ts.Add(time.Hour),
			Hours: n,
			Peak:  peak,
			Avg:   sum / n,
		})
		i = j
	}
	sort.Slice(windows, func(a, b int) bool {
		if windows[a].Peak != windows[b].Peak {
			return windows[a].Peak > windows[b].Peak
		}
		return windows[a].Start.Before(windows[b].Start)
	})
	if len(windows) > top {
		windows = windows[:top]
	}
	return windows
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

func groupByLocalDay(hours []store.ForecastHour) []dayGroup {
	byDay := map[string]*dayGroup{}
	var keys []string
	for _, h := range hours {
		loc := clock.Local(h.Ts)
		dayKey := loc.Format("2006-01-02")
		g, ok := byDay[dayKey]
		if !ok {
			day := time.Date(loc.Year(), loc.Month(), loc.Day(), 0, 0, 0, 0, loc.Location())
			g = &dayGroup{Local: day, Hours: make([]store.ForecastHour, 24)}
			byDay[dayKey] = g
			keys = append(keys, dayKey)
		}
		g.Hours[loc.Hour()] = h
	}
	sort.Strings(keys)
	out := make([]dayGroup, 0, len(keys))
	for _, k := range keys {
		out = append(out, *byDay[k])
	}
	return out
}

// enrichDays decorates each dayGroup with the summary fields (peak, stars,
// swell range, day/date labels) and the 3-hour key picks. Called once per
// page render after groupByLocalDay + surfline/lightning map builds.
func enrichDays(days []dayGroup, now time.Time, sl map[int64]SurflineCell, lit map[int64]lightningCell) []dayGroup {
	for i := range days {
		d := &days[i]
		peak := 0
		for _, h := range d.Hours {
			if h.Ts.IsZero() {
				continue
			}
			if h.Score > peak {
				peak = h.Score
			}
		}
		d.PeakScore = peak
		d.PeakLabel = scoring.Label(peak)
		d.Stars = starsOf(peak)
		d.SwellRange = swellRangeLabel(d.Hours)
		d.DayLabel = dayLabel(d.Local, now)
		d.DateLabel = d.Local.Format("1/2")
		d.Key3hr = keyHours(*d, now, sl, lit)
	}
	return days
}

// buildHoursPayload flattens a week of forecast hours into the enriched shape
// the Alpine drawer consumes. Unix ts is the lookup key client-side.
func buildHoursPayload(hours []store.ForecastHour, sl map[int64]SurflineCell, lit map[int64]lightningCell) []hourJSON {
	out := make([]hourJSON, 0, len(hours))
	for _, h := range hours {
		out = append(out, toHourJSON(h, sl[h.Ts.Unix()], lit[h.Ts.Unix()]))
	}
	return out
}

func snapshotFromForecastHour(h store.ForecastHour, bar scoring.BarKind) (scoring.Inputs, scoring.FactorBreakdown) {
	in := scoring.Inputs{
		At:                 h.Ts,
		PrimarySwellHFt:    h.SwellHFt,
		PrimarySwellPS:     h.SwellPS,
		PrimarySwellDirDeg: h.SwellDirDeg,
		WindSpeedKt:        h.WindKt,
		WindDirDeg:         h.WindDir,
		TideFt:             h.TideFt,
		BarState:           bar,
	}
	if in.BarState == "" {
		in.BarState = scoring.BarUnknown
	}
	fb := scoring.FactorBreakdown{
		Base:   h.Base,
		Jetty:  h.Jetty,
		Tide:   h.Tide,
		Wind:   h.Wind,
		Shadow: h.Shadow,
		Bar:    h.Bar,
	}
	return in, fb
}

func toSessionRows(sess []store.Session) []sessionRow {
	out := make([]sessionRow, 0, len(sess))
	for _, s := range sess {
		row := sessionRow{
			S:          s,
			LocalStart: clock.Local(s.SessionStart),
		}
		if s.ForecastScore.Valid {
			row.Delta = s.Rating - int(s.ForecastScore.Int64)
		}
		if s.Notes.Valid {
			row.Notes = s.Notes.String
		}
		out = append(out, row)
	}
	return out
}

func defaultSessionForm() sessionForm {
	return sessionForm{
		DefaultStart: clock.Local(time.Now()).Format("2006-01-02T15:04"),
		BarStates:    []string{"unknown", "post-bypass", "normal", "pre-dredge", "storm-reset"},
		Peaks:        []string{"", "first", "second", "third", "ok_signs", "other"},
	}
}

func parseSessionForm(r *http.Request) (store.SessionDraft, error) {
	d := store.SessionDraft{}
	startStr := strings.TrimSpace(r.FormValue("session_start"))
	if startStr == "" {
		return d, errors.New("session start is required")
	}
	// datetime-local sends "2006-01-02T15:04" with no TZ; interpret as Eastern
	// (the break's TZ) and persist UTC. Matches how we render it back.
	t, err := time.ParseInLocation("2006-01-02T15:04", startStr, clock.Eastern())
	if err != nil {
		return d, fmt.Errorf("invalid session start: %w", err)
	}
	d.SessionStart = t.UTC()

	if endStr := strings.TrimSpace(r.FormValue("session_end")); endStr != "" {
		end, err := time.ParseInLocation("2006-01-02T15:04", endStr, clock.Eastern())
		if err != nil {
			return d, fmt.Errorf("invalid session end: %w", err)
		}
		e := end.UTC()
		d.SessionEnd = &e
	}

	rating, err := strconv.Atoi(strings.TrimSpace(r.FormValue("rating")))
	if err != nil || rating < 0 || rating > 100 {
		return d, errors.New("rating must be 0-100")
	}
	d.Rating = rating

	d.Peak = strings.TrimSpace(r.FormValue("peak"))
	d.Equipment = strings.TrimSpace(r.FormValue("equipment"))
	d.Notes = strings.TrimSpace(r.FormValue("notes"))

	bar := strings.TrimSpace(r.FormValue("bar_state"))
	if bar == "" {
		bar = "unknown"
	}
	d.BarState = scoring.BarKind(bar)
	return d, nil
}

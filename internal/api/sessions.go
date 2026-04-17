package api

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/push"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

// Session is the wire shape for a row in GET /api/sessions.
type Session struct {
	ID            int64      `json:"id"`
	LoggedAt      time.Time  `json:"logged_at"`
	SessionStart  time.Time  `json:"session_start"`
	SessionEnd    *time.Time `json:"session_end,omitempty"`
	Rating        int        `json:"rating"`
	Peak          string     `json:"peak,omitempty"`
	Equipment     string     `json:"equipment,omitempty"`
	Notes         string     `json:"notes,omitempty"`
	BarState      string     `json:"bar_state,omitempty"`
	ForecastScore *int       `json:"forecast_score,omitempty"`
	GenericScore  *int       `json:"generic_score,omitempty"`
	Delta         *int       `json:"delta,omitempty"`
}

type sessionsResponse struct {
	Sessions []Session `json:"sessions"`
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleSessionsList(w, r)
	case http.MethodPost:
		s.handleSessionsCreate(w, r)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleSessionsList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	limit := 50
	if q := r.URL.Query().Get("limit"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	rows, err := s.DB.ListRecentSessions(ctx, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := sessionsResponse{Sessions: make([]Session, 0, len(rows))}
	for _, row := range rows {
		resp.Sessions = append(resp.Sessions, toSessionJSON(row))
	}
	writeJSON(w, http.StatusOK, resp)
}

// SessionDraftJSON is the wire shape for POST /api/sessions. Mirrors the
// HTML form in internal/web: rating 0-100, peak/equipment/notes free strings,
// bar_state one of the scoring.BarKind constants. All times in RFC3339 UTC —
// the client handles local-to-UTC conversion.
type SessionDraftJSON struct {
	SessionStart time.Time  `json:"session_start"`
	SessionEnd   *time.Time `json:"session_end,omitempty"`
	Rating       int        `json:"rating"`
	Peak         string     `json:"peak,omitempty"`
	Equipment    string     `json:"equipment,omitempty"`
	Notes        string     `json:"notes,omitempty"`
	BarState     string     `json:"bar_state,omitempty"`

	// Bandit plumbing: if the client recorded a peak recommendation via
	// /api/peak, echo the context + pull id back so we can attribute reward to
	// the right pull.
	PeakContext string `json:"peak_context,omitempty"`
	PeakPullID  int64  `json:"peak_pull_id,omitempty"`
}

func (s *Server) handleSessionsCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body SessionDraftJSON
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json: "+err.Error())
		return
	}
	draft, err := draftFromJSON(body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	if fh, ok, ferr := s.DB.NearestForecastHour(ctx, draft.SessionStart); ferr == nil && ok {
		draft.Inputs, draft.Factors = snapshotFromForecastHour(fh, draft.BarState)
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
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	recordPeakBanditReward(ctx, s.DB, body, draft, sessionID)
	_ = push.AttributeSession(ctx, s.DB, sessionID, draft.SessionStart, draft.Rating)

	writeJSON(w, http.StatusCreated, map[string]int64{"id": sessionID})
}

func draftFromJSON(b SessionDraftJSON) (store.SessionDraft, error) {
	d := store.SessionDraft{}
	if b.SessionStart.IsZero() {
		return d, errors.New("session_start required")
	}
	d.SessionStart = b.SessionStart.UTC()
	if b.SessionEnd != nil {
		e := b.SessionEnd.UTC()
		d.SessionEnd = &e
	}
	if b.Rating < 0 || b.Rating > 100 {
		return d, errors.New("rating must be 0-100")
	}
	d.Rating = b.Rating
	d.Peak = b.Peak
	d.Equipment = b.Equipment
	d.Notes = b.Notes
	if b.BarState == "" {
		d.BarState = scoring.BarUnknown
	} else {
		d.BarState = scoring.BarKind(b.BarState)
	}
	return d, nil
}

// recordPeakBanditReward mirrors internal/web's handler: reward under the
// conditioned context and (when non-empty) the marginal one, then attach the
// pull row to this session. Silent no-op on any failure — session is saved.
func recordPeakBanditReward(ctx context.Context, db *store.DB, body SessionDraftJSON, d store.SessionDraft, sessionID int64) {
	if d.Peak == "" {
		return
	}
	reward := float64(d.Rating) / 100.0
	_ = db.RecordReward(ctx, store.ScopePeak, body.PeakContext, d.Peak, reward)
	if body.PeakContext != "" {
		_ = db.RecordReward(ctx, store.ScopePeak, "", d.Peak, reward)
	}
	if body.PeakPullID != 0 {
		_ = db.AttachPullReward(ctx, body.PeakPullID, sessionID, d.Peak, reward)
	}
}

// snapshotFromForecastHour reconstructs the Inputs + FactorBreakdown stored
// alongside a session from the forecast_hourly row that covered that hour.
// Mirrors internal/web's helper of the same name; duplicated here so the api
// package stays standalone rather than importing web.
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

func toSessionJSON(s store.Session) Session {
	j := Session{
		ID:           s.ID,
		LoggedAt:     s.LoggedAt,
		SessionStart: s.SessionStart,
		Rating:       s.Rating,
	}
	if s.SessionEnd.Valid {
		t := s.SessionEnd.Time
		j.SessionEnd = &t
	}
	if s.Peak.Valid {
		j.Peak = s.Peak.String
	}
	if s.Equipment.Valid {
		j.Equipment = s.Equipment.String
	}
	if s.Notes.Valid {
		j.Notes = s.Notes.String
	}
	if s.BarState.Valid {
		j.BarState = s.BarState.String
	}
	if s.ForecastScore.Valid {
		v := int(s.ForecastScore.Int64)
		j.ForecastScore = &v
		d := s.Rating - v
		j.Delta = &d
	}
	if s.GenericScore.Valid {
		v := int(s.GenericScore.Int64)
		j.GenericScore = &v
	}
	return j
}

// --- calibration ---

type calibrationResponse struct {
	Count            int             `json:"count"`
	MeanBias         float64         `json:"mean_bias"`
	RecentResiduals  []residualPoint `json:"recent_residuals"`
}

type residualPoint struct {
	Ts       time.Time `json:"ts"`
	Forecast int       `json:"forecast"`
	Actual   int       `json:"actual"`
}

func (s *Server) handleCalibration(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx := r.Context()
	rows, err := s.DB.ListRecentSessions(ctx, 200)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := calibrationResponse{RecentResiduals: []residualPoint{}}
	var sum float64
	for _, row := range rows {
		if !row.ForecastScore.Valid {
			continue
		}
		resp.Count++
		resid := row.Rating - int(row.ForecastScore.Int64)
		sum += float64(resid)
		if len(resp.RecentResiduals) < 30 {
			resp.RecentResiduals = append(resp.RecentResiduals, residualPoint{
				Ts:       row.SessionStart,
				Forecast: int(row.ForecastScore.Int64),
				Actual:   row.Rating,
			})
		}
	}
	if resp.Count > 0 {
		resp.MeanBias = math.Round((sum/float64(resp.Count))*10) / 10
	}
	writeJSON(w, http.StatusOK, resp)
}

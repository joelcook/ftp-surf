package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/bandit"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

// peakArms mirrors internal/web's peakArms. Kept in sync by convention; a
// mismatch means the iOS app and the web app would see different action
// spaces for the same bandit, which is not a situation we want.
var peakArms = []string{"first", "second", "third", "ok_signs", "other"}

// minContextPulls is the same threshold as internal/web: fall back to the
// marginal context when the conditioned one hasn't seen enough data yet.
const minContextPulls = 3

type peakResponse struct {
	Recommended string     `json:"recommended"`
	PullID      int64      `json:"pull_id"`
	Context     string     `json:"context"`
	ArmStates   []armState `json:"arm_states"`
}

type armState struct {
	Name  string  `json:"name"`
	Pulls int     `json:"pulls"`
	Mean  float64 `json:"mean"`
}

func (s *Server) handlePeak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx := r.Context()
	target := time.Now().UTC()
	if q := r.URL.Query().Get("at"); q != "" {
		n, err := strconv.ParseInt(q, 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid at (want unix seconds)")
			return
		}
		target = time.Unix(n, 0).UTC()
	}

	cur, ok, err := s.DB.NearestForecastHour(ctx, target)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "no forecast near that hour")
		return
	}

	key := peakContextKey(cur)
	useKey := key
	if n, _ := s.DB.TotalPulls(ctx, store.ScopePeak, key); n < minContextPulls {
		useKey = ""
	}

	arms, err := s.DB.LoadArms(ctx, store.ScopePeak, useKey, peakArms)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	rec := bandit.Sample(arms, nil)

	pullID, _ := s.DB.RecordPull(ctx, store.ScopePeak, key, rec.Arm)

	marg, _ := s.DB.LoadArms(ctx, store.ScopePeak, "", peakArms)
	states := make([]armState, 0, len(marg))
	for _, a := range marg {
		states = append(states, armState{Name: a.Name, Pulls: a.Pulls, Mean: a.Mean()})
	}

	writeJSON(w, http.StatusOK, peakResponse{
		Recommended: rec.Arm,
		PullID:      pullID,
		Context:     key,
		ArmStates:   states,
	})
}

// peakContextKey bins a forecast hour into the bandit's (size, dir, tide)
// triple. Mirrors internal/web's function of the same name.
func peakContextKey(h store.ForecastHour) string {
	return bandit.ContextKey(
		bandit.SizeBucket(h.SwellHFt),
		bandit.DirSector(h.SwellDirDeg),
		bandit.TideBucket(h.TideFt),
	)
}

// Package api serves the JSON API consumed by the native iOS app. The wire
// format is versioned via explicit response structs so the underlying store
// layout can evolve without breaking the client. No HTML, no templates —
// internal/web still handles that for the browser UI.
package api

import (
	"encoding/json"
	"net/http"

	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

type Server struct {
	DB       *store.DB
	Forecast forecast.Config
}

func New(db *store.DB, fcfg forecast.Config) *Server {
	return &Server{DB: db, Forecast: fcfg}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/now", s.handleNow)
	mux.HandleFunc("/api/forecast", s.handleForecast)
	mux.HandleFunc("/api/sessions", s.handleSessions)
	mux.HandleFunc("/api/calibration", s.handleCalibration)
	mux.HandleFunc("/api/peak", s.handlePeak)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

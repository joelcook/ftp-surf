package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/scoring"
)

type Session struct {
	ID                    int64
	LoggedAt              time.Time
	SessionStart          time.Time
	SessionEnd            sql.NullTime
	Rating                int
	Peak                  sql.NullString
	Equipment             sql.NullString
	Notes                 sql.NullString
	BarState              sql.NullString
	ForecastScore         sql.NullInt64
	ForecastCoeffsVersion sql.NullString
	GenericScore          sql.NullInt64
	Inputs                scoring.Inputs
	Factors               scoring.FactorBreakdown
}

type SessionDraft struct {
	SessionStart  time.Time
	SessionEnd    *time.Time
	Rating        int
	Peak          string
	Equipment     string
	Notes         string
	BarState      scoring.BarKind
	ForecastScore *int
	GenericScore  *int
	CoeffsVersion string
	Inputs        scoring.Inputs
	Factors       scoring.FactorBreakdown
}

func (db *DB) InsertSession(ctx context.Context, d SessionDraft) (int64, error) {
	inputsJSON, err := json.Marshal(d.Inputs)
	if err != nil {
		return 0, fmt.Errorf("inputs marshal: %w", err)
	}
	factorsJSON, err := json.Marshal(d.Factors)
	if err != nil {
		return 0, fmt.Errorf("factors marshal: %w", err)
	}
	var endUnix sql.NullInt64
	if d.SessionEnd != nil {
		endUnix = sql.NullInt64{Int64: d.SessionEnd.Unix(), Valid: true}
	}
	var fScore sql.NullInt64
	if d.ForecastScore != nil {
		fScore = sql.NullInt64{Int64: int64(*d.ForecastScore), Valid: true}
	}
	var gScore sql.NullInt64
	if d.GenericScore != nil {
		gScore = sql.NullInt64{Int64: int64(*d.GenericScore), Valid: true}
	}

	result, err := db.Write.ExecContext(ctx, `
INSERT INTO sessions (
  logged_at, session_start, session_end, rating, peak, equipment, notes,
  bar_state, forecast_score, forecast_coeffs_version, inputs_json, factors_json, generic_score
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		time.Now().Unix(), d.SessionStart.Unix(), endUnix,
		d.Rating,
		nullS(d.Peak), nullS(d.Equipment), nullS(d.Notes),
		nullS(string(d.BarState)),
		fScore, nullS(d.CoeffsVersion),
		string(inputsJSON), string(factorsJSON), gScore,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) ListRecentSessions(ctx context.Context, limit int) ([]Session, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.Read.QueryContext(ctx, `
SELECT id, logged_at, session_start, session_end, rating, peak, equipment, notes,
       bar_state, forecast_score, forecast_coeffs_version, generic_score, inputs_json, factors_json
FROM sessions ORDER BY session_start DESC LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var s Session
		var loggedUnix, startUnix int64
		var endUnix sql.NullInt64
		var inputsStr, factorsStr string
		if err := rows.Scan(
			&s.ID, &loggedUnix, &startUnix, &endUnix,
			&s.Rating, &s.Peak, &s.Equipment, &s.Notes,
			&s.BarState, &s.ForecastScore, &s.ForecastCoeffsVersion,
			&s.GenericScore, &inputsStr, &factorsStr,
		); err != nil {
			return nil, err
		}
		s.LoggedAt = unixToTime(loggedUnix)
		s.SessionStart = unixToTime(startUnix)
		if endUnix.Valid {
			s.SessionEnd = sql.NullTime{Time: unixToTime(endUnix.Int64), Valid: true}
		}
		_ = json.Unmarshal([]byte(inputsStr), &s.Inputs)
		_ = json.Unmarshal([]byte(factorsStr), &s.Factors)
		out = append(out, s)
	}
	return out, rows.Err()
}

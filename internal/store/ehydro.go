package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/ingest/ehydro"
)

// UpsertEHydroSurvey is idempotent on job_id. Surveys are immutable once
// uploaded, so COALESCE isn't needed — overwrite is fine.
func (db *DB) UpsertEHydroSurvey(ctx context.Context, rec ehydro.SurveyRecord, fetchedAt int64) error {
	_, err := db.Write.ExecContext(ctx, `
INSERT INTO ehydro_surveys (job_id, feature_name, survey_type, date_start, date_end, district, source_agency, fetched_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(job_id) DO UPDATE SET
  feature_name  = excluded.feature_name,
  survey_type   = excluded.survey_type,
  date_start    = excluded.date_start,
  date_end      = excluded.date_end,
  district      = excluded.district,
  source_agency = excluded.source_agency,
  fetched_at    = excluded.fetched_at
`,
		rec.JobID, rec.FeatureName, nullS(rec.SurveyType),
		rec.DateStart.Unix(), rec.DateEnd.Unix(),
		nullS(rec.District), nullS(rec.SourceAgency),
		fetchedAt,
	)
	return err
}

// ListEHydroSurveys returns all surveys for a district, ordered by date_end DESC.
func (db *DB) ListEHydroSurveys(ctx context.Context, district string) ([]ehydro.SurveyRecord, error) {
	rows, err := db.Read.QueryContext(ctx, `
SELECT job_id, feature_name, COALESCE(survey_type,''), date_start, date_end, COALESCE(district,''), COALESCE(source_agency,'')
FROM ehydro_surveys
WHERE district = ? OR ? = ''
ORDER BY date_end DESC
`, district, district)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ehydro.SurveyRecord
	for rows.Next() {
		var r ehydro.SurveyRecord
		var startUnix, endUnix int64
		if err := rows.Scan(&r.JobID, &r.FeatureName, &r.SurveyType, &startUnix, &endUnix, &r.District, &r.SourceAgency); err != nil {
			return nil, err
		}
		r.DateStart = time.Unix(startUnix, 0).UTC()
		r.DateEnd = time.Unix(endUnix, 0).UTC()
		out = append(out, r)
	}
	return out, rows.Err()
}

// BarStateObs is a single row of the bar_state_obs table — one event derived
// from some external signal (eHydro cluster, NGDC seed, storm-reset trigger).
type BarStateObs struct {
	ID         int64
	Source     string
	State      string
	ObservedAt time.Time
	RecordedAt time.Time
	Reason     sql.NullString
	Evidence   sql.NullString
}

// InsertBarStateObs writes a new row. Caller should typically check
// LatestBarState first and skip the insert if state+source+reason are unchanged
// — avoids log spam on every ingest cycle.
func (db *DB) InsertBarStateObs(ctx context.Context, source, state, reason, evidence string, observedAt time.Time) (int64, error) {
	now := time.Now().UTC().Unix()
	res, err := db.Write.ExecContext(ctx, `
INSERT INTO bar_state_obs (source, state, observed_at, recorded_at, reason, evidence)
VALUES (?, ?, ?, ?, ?, ?)
`, source, state, observedAt.Unix(), now, nullS(reason), nullS(evidence))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// LatestBarState returns the most recent bar_state_obs row (by observed_at).
// Returns (zero, nil) if the table is empty — in practice migration 0004 seeds
// a row so this shouldn't happen.
func (db *DB) LatestBarState(ctx context.Context) (BarStateObs, error) {
	var b BarStateObs
	var observedUnix, recordedUnix int64
	err := db.Read.QueryRowContext(ctx, `
SELECT id, source, state, observed_at, recorded_at, reason, evidence
FROM bar_state_obs
ORDER BY observed_at DESC, id DESC
LIMIT 1
`).Scan(&b.ID, &b.Source, &b.State, &observedUnix, &recordedUnix, &b.Reason, &b.Evidence)
	if err != nil {
		return b, err
	}
	b.ObservedAt = time.Unix(observedUnix, 0).UTC()
	b.RecordedAt = time.Unix(recordedUnix, 0).UTC()
	return b, nil
}

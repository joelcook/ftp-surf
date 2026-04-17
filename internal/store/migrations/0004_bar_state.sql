-- USACE eHydro hydrographic survey metadata. One row per SurveyJob feature from
-- the FeatureServer. Keyed on the survey's surveyjobidpk so re-fetches are
-- idempotent.
CREATE TABLE ehydro_surveys (
  job_id        TEXT    PRIMARY KEY,
  feature_name  TEXT    NOT NULL,
  survey_type   TEXT,
  date_start    INTEGER NOT NULL,   -- unix seconds, UTC
  date_end      INTEGER NOT NULL,
  district      TEXT,
  source_agency TEXT,
  fetched_at    INTEGER NOT NULL
);
CREATE INDEX idx_ehydro_surveys_end ON ehydro_surveys(date_end DESC);

-- Inferred bar state from external signals. Sources: 'ehydro' (survey-cluster
-- heuristic), 'ngdc' (baseline seed), 'storm' (NDBC Hs rule), 'manual'
-- (operator override via /admin or future endpoint). Reader queries
-- ORDER BY observed_at DESC LIMIT 1 — most recent event wins.
CREATE TABLE bar_state_obs (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  source      TEXT    NOT NULL,
  state       TEXT    NOT NULL CHECK (state IN ('post-bypass','normal','pre-dredge','storm-reset','unknown')),
  observed_at INTEGER NOT NULL,   -- unix seconds — when the *event* occurred
  recorded_at INTEGER NOT NULL,   -- unix seconds — when we wrote the row
  reason      TEXT,               -- human-readable explanation for debugging
  evidence    TEXT                -- JSON payload, e.g. cluster dates or buoy row ids
);
CREATE INDEX idx_bar_state_obs_observed ON bar_state_obs(observed_at DESC);

-- Baseline seed from NOAA NCEI Coastal Relief Model vol 2 (Southeast Atlantic),
-- mean depth over the Fort Pierce Inlet jetty ROI. Placed at the CRM vol 2
-- publication date (2009-03-01) as a pre-everything prior. Removed or
-- superseded by later ehydro/storm rows automatically.
INSERT INTO bar_state_obs (source, state, observed_at, recorded_at, reason, evidence)
VALUES (
  'ngdc',
  'normal',
  1235865600,   -- 2009-03-01 UTC (CRM vol 2 revision date)
  strftime('%s','now'),
  'NCEI Coastal Relief Model baseline — prior before any eHydro data arrives',
  '{"dataset":"crm_vol2_southeast_atlantic","roi_mean_depth_ft":4.2}'
);

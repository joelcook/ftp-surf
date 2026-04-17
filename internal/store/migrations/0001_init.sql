CREATE TABLE obs_buoy (
  station       TEXT    NOT NULL,
  ts            INTEGER NOT NULL,
  wvht_m        REAL,
  dpd_s         REAL,
  apd_s         REAL,
  mwd_deg       REAL,
  wspd_ms       REAL,
  wdir_deg      REAL,
  gst_ms        REAL,
  wtmp_c        REAL,
  swell_h_m     REAL,
  swell_p_s     REAL,
  swell_dir_deg REAL,
  wsea_h_m      REAL,
  wsea_p_s      REAL,
  wsea_dir_deg  REAL,
  steepness     TEXT,
  raw_txt       TEXT,
  raw_spec      TEXT,
  fetched_at    INTEGER NOT NULL,
  PRIMARY KEY (station, ts)
);

CREATE INDEX idx_obs_buoy_ts ON obs_buoy(ts DESC);

CREATE TABLE tide_predictions (
  station    TEXT    NOT NULL,
  ts         INTEGER NOT NULL,
  kind       TEXT    NOT NULL CHECK (kind IN ('H','L')),
  level_ft   REAL    NOT NULL,
  datum      TEXT    NOT NULL DEFAULT 'MLLW',
  fetched_at INTEGER NOT NULL,
  PRIMARY KEY (station, ts)
);

CREATE TABLE wind_forecast (
  run_at   INTEGER NOT NULL,
  ts       INTEGER NOT NULL,
  wspd_kt  REAL,
  wdir_deg REAL,
  gst_kt   REAL,
  PRIMARY KEY (run_at, ts)
);

CREATE INDEX idx_wind_forecast_ts ON wind_forecast(ts);

CREATE TABLE marine_forecast (
  run_at        INTEGER NOT NULL,
  ts            INTEGER NOT NULL,
  swell_h_ft    REAL,
  swell_p_s     REAL,
  swell_dir_deg REAL,
  wsea_h_ft     REAL,
  wsea_p_s      REAL,
  wsea_dir_deg  REAL,
  PRIMARY KEY (run_at, ts)
);

CREATE INDEX idx_marine_forecast_ts ON marine_forecast(ts);

CREATE TABLE coeff_sets (
  version    TEXT    PRIMARY KEY,
  created_at INTEGER NOT NULL,
  active     INTEGER NOT NULL DEFAULT 0,
  json       TEXT    NOT NULL
);

CREATE TABLE forecast_hourly (
  ts              INTEGER PRIMARY KEY,
  computed_at     INTEGER NOT NULL,
  coeffs_version  TEXT    NOT NULL,
  score           INTEGER NOT NULL,
  generic         INTEGER NOT NULL,
  base            REAL,
  jetty           REAL,
  tide            REAL,
  wind            REAL,
  shadow          REAL,
  bar             REAL,
  wind_kt         REAL,
  wind_dir        REAL,
  tide_ft         REAL,
  swell_h_ft      REAL,
  swell_p_s       REAL,
  swell_dir_deg   REAL,
  reasoning_json  TEXT
);

CREATE TABLE sessions (
  id                      INTEGER PRIMARY KEY AUTOINCREMENT,
  logged_at               INTEGER NOT NULL,
  session_start           INTEGER NOT NULL,
  session_end             INTEGER,
  rating                  INTEGER NOT NULL CHECK (rating BETWEEN 0 AND 100),
  peak                    TEXT    CHECK (peak IN ('first','second','third','ok_signs','other')),
  crowd                   TEXT    CHECK (crowd IN ('empty','moderate','heavy','zoo')),
  equipment               TEXT,
  notes                   TEXT,
  bar_state               TEXT    CHECK (bar_state IN ('post-bypass','normal','pre-dredge','storm-reset','unknown')),
  forecast_score          INTEGER,
  forecast_coeffs_version TEXT,
  inputs_json             TEXT    NOT NULL,
  factors_json            TEXT    NOT NULL,
  generic_score           INTEGER
);

CREATE INDEX idx_sessions_start ON sessions(session_start DESC);

CREATE TABLE ingest_health (
  source        TEXT    PRIMARY KEY,
  last_ok_at    INTEGER NOT NULL,
  last_error_at INTEGER,
  last_error    TEXT
);

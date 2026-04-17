CREATE TABLE surfline_rating (
  spot_id    TEXT    NOT NULL,
  run_at     INTEGER NOT NULL,
  ts         INTEGER NOT NULL,
  key        TEXT    NOT NULL,
  value      REAL    NOT NULL,
  fetched_at INTEGER NOT NULL,
  PRIMARY KEY (spot_id, run_at, ts)
);

CREATE INDEX idx_surfline_rating_ts ON surfline_rating(ts);

CREATE TABLE surfline_surf (
  spot_id    TEXT    NOT NULL,
  run_at     INTEGER NOT NULL,
  ts         INTEGER NOT NULL,
  min_ft     REAL    NOT NULL,
  max_ft     REAL    NOT NULL,
  plus       INTEGER NOT NULL DEFAULT 0,
  human      TEXT    NOT NULL,
  raw_min_ft REAL,
  raw_max_ft REAL,
  fetched_at INTEGER NOT NULL,
  PRIMARY KEY (spot_id, run_at, ts)
);

CREATE INDEX idx_surfline_surf_ts ON surfline_surf(ts);

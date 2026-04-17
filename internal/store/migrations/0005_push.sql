-- Native device push tokens. 'apns' now, 'fcm' later. installation_id
-- distinguishes re-installs (same user, new token) — bumped by the phone app
-- when it regenerates the device token so we can retire stale rows cleanly.
CREATE TABLE push_devices (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  platform        TEXT    NOT NULL CHECK (platform IN ('apns','fcm')),
  token           TEXT    NOT NULL,
  installation_id TEXT    NOT NULL,
  created_at      INTEGER NOT NULL,
  last_ok_at      INTEGER,
  failures        INTEGER NOT NULL DEFAULT 0,
  UNIQUE (platform, token)
);
CREATE INDEX idx_push_devices_platform ON push_devices(platform, failures);

-- Scheduler decisions — one row per bandit call (notify or quiet). Mapped 1:1
-- to a bandit_pulls row so session logging can attribute rewards back to the
-- right arm+context.
CREATE TABLE push_events (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  pull_id     INTEGER NOT NULL,
  target_ts   INTEGER NOT NULL,
  score       INTEGER NOT NULL,
  arm         TEXT    NOT NULL CHECK (arm IN ('notify','quiet')),
  context_key TEXT    NOT NULL,
  sent_at     INTEGER NOT NULL,
  delivered   INTEGER NOT NULL DEFAULT 0,
  FOREIGN KEY (pull_id) REFERENCES bandit_pulls(id)
);
CREATE INDEX idx_push_events_target ON push_events(target_ts DESC);
CREATE INDEX idx_push_events_sent ON push_events(sent_at DESC);

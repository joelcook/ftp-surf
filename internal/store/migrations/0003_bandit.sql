-- Bandit arms: one row per (scope, context_key, arm_name). context_key is the
-- empty string for the marginal arm (no conditioning) and a short descriptor
-- like "size=sm,dir=NE,tide=hi" for a conditioned arm. α and β are Beta
-- parameters updated with graded rewards in [0,1].
CREATE TABLE bandit_arms (
  scope       TEXT    NOT NULL,
  context_key TEXT    NOT NULL,
  arm_name    TEXT    NOT NULL,
  alpha       REAL    NOT NULL DEFAULT 1.0,
  beta        REAL    NOT NULL DEFAULT 1.0,
  pulls       INTEGER NOT NULL DEFAULT 0,
  updated_at  INTEGER NOT NULL,
  PRIMARY KEY (scope, context_key, arm_name)
);

-- Optional audit log of recommendations and rewards, for later analysis.
-- Rewards flow: reward/session_id/recorded_at are NULL at recommend-time and
-- filled in when the session is logged.
CREATE TABLE bandit_pulls (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  scope        TEXT    NOT NULL,
  context_key  TEXT    NOT NULL,
  recommended  TEXT    NOT NULL,
  chosen       TEXT,
  pulled_at    INTEGER NOT NULL,
  session_id   INTEGER,
  reward       REAL,
  recorded_at  INTEGER
);

CREATE INDEX idx_bandit_pulls_session ON bandit_pulls(session_id);
CREATE INDEX idx_bandit_pulls_scope_ctx ON bandit_pulls(scope, context_key, pulled_at);

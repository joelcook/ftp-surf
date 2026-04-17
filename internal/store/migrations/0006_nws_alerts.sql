-- Active NWS alerts relevant to surf-safety (thunderstorm / tornado /
-- special marine warnings). We upsert on id — the NWS-provided URI is
-- stable across fetches — then query rows whose window overlaps a target
-- forecast hour. Rows outlive their expires_unix until pruned; the API
-- handler filters by time, so stale rows are harmless but waste space.
CREATE TABLE nws_alerts (
  id           TEXT    PRIMARY KEY,
  event        TEXT    NOT NULL,
  severity     TEXT    NOT NULL,
  headline     TEXT    NOT NULL,
  onset_unix   INTEGER NOT NULL,
  expires_unix INTEGER NOT NULL,
  fetched_at   INTEGER NOT NULL
);
CREATE INDEX idx_nws_alerts_expires ON nws_alerts(expires_unix);

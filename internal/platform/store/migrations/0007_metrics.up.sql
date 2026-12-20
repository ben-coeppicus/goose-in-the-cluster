-- Metrics: forced binary consent lives on session. Anonymous points queue here
-- until the pluggable collector drains them; batches dedup by batchId (24h).
-- Vitals history is a persisted time-series (downsampled on read).

CREATE TABLE metrics_state (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    collector     TEXT NOT NULL DEFAULT 'noop',
    endpoint      TEXT,
    key_ref       TEXT,
    sampling_rate REAL NOT NULL DEFAULT 1,
    session_ref   TEXT NOT NULL DEFAULT '',
    queued        INTEGER NOT NULL DEFAULT 0,
    sent          INTEGER NOT NULL DEFAULT 0,
    last_send_at  TEXT,
    last_error    TEXT
);

INSERT INTO metrics_state (id, session_ref) VALUES (1, '');

CREATE TABLE metrics_queue (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    at          TEXT NOT NULL,
    session_ref TEXT NOT NULL DEFAULT '',
    point       TEXT NOT NULL DEFAULT '{}',
    sent        INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL
);

CREATE INDEX idx_metrics_queue_sent ON metrics_queue(sent, created_at);

CREATE TABLE metrics_batches (
    batch_id    TEXT PRIMARY KEY,
    accepted    INTEGER NOT NULL DEFAULT 0,
    received_at TEXT NOT NULL
);

CREATE TABLE vitals_samples (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    at         TEXT NOT NULL,
    overall    TEXT NOT NULL DEFAULT 'unknown',
    sample     TEXT NOT NULL DEFAULT '{}'
);

CREATE INDEX idx_vitals_at ON vitals_samples(at);

-- Optional OIDC login flow: short-lived state/nonce for CSRF protection.
CREATE TABLE oidc_states (
    state      TEXT PRIMARY KEY,
    nonce      TEXT NOT NULL,
    verifier   TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

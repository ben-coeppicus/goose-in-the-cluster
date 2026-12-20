-- The event log is the backbone: SSE resume (Last-Event-ID), replay trail
-- (FR-32) and attribution all derive from this append-only table.
-- actor is internal (player ULID | 'goose' | 'system'); the API envelope
-- does not carry it, replay entries do.

CREATE TABLE events (
    id         TEXT PRIMARY KEY,
    type       TEXT NOT NULL,
    time       TEXT NOT NULL,
    run_id     TEXT,
    visibility TEXT NOT NULL DEFAULT 'public',
    role_id    TEXT,
    player_id  TEXT,
    actor      TEXT NOT NULL DEFAULT 'system',
    payload    TEXT NOT NULL DEFAULT '{}'
);

CREATE INDEX idx_events_run ON events(run_id, id);
CREATE INDEX idx_events_type ON events(type, id);

CREATE TABLE trail_entries (
    run_id          TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    seq             INTEGER NOT NULL,
    time            TEXT NOT NULL,
    actor_player_id TEXT,
    actor_flock_id  TEXT,
    action          TEXT NOT NULL,
    resource_ref    TEXT NOT NULL DEFAULT '',
    attribution     TEXT NOT NULL DEFAULT 'visible',
    cross_flock     INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (run_id, seq)
);

CREATE TABLE chaos_alerts (
    id           TEXT PRIMARY KEY,
    run_id       TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    incident_id  TEXT NOT NULL,
    layer        TEXT NOT NULL,
    severity     TEXT NOT NULL DEFAULT 'medium',
    title        TEXT NOT NULL,
    target_ref   TEXT,
    status       TEXT NOT NULL DEFAULT 'active',
    fired_at     TEXT NOT NULL,
    contained_at TEXT
);

CREATE INDEX idx_alerts_run ON chaos_alerts(run_id, fired_at);

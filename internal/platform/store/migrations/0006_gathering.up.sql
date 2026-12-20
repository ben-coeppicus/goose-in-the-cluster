-- Co-op gathering mechanics (modes.md): the honk, interference flags, host
-- penalties. Plus campaign arc memory and staging jobs.

CREATE TABLE honks (
    id                  TEXT PRIMARY KEY,
    flock_id            TEXT NOT NULL REFERENCES flocks(id) ON DELETE CASCADE,
    message             TEXT NOT NULL DEFAULT '',
    objective_id        TEXT,
    status              TEXT NOT NULL DEFAULT 'open',
    answered_by_flock_id TEXT,
    at                  TEXT NOT NULL,
    expires_at          TEXT
);

CREATE INDEX idx_honks_status ON honks(status);

CREATE TABLE flags (
    id        TEXT PRIMARY KEY,
    kind      TEXT NOT NULL,
    flock_id  TEXT,
    player_id TEXT,
    trail_seq INTEGER,
    detail    TEXT NOT NULL DEFAULT '',
    at        TEXT NOT NULL
);

CREATE TABLE penalties (
    id        TEXT PRIMARY KEY,
    flock_id  TEXT NOT NULL REFERENCES flocks(id) ON DELETE CASCADE,
    player_id TEXT,
    reason    TEXT NOT NULL,
    points    REAL NOT NULL,
    at        TEXT NOT NULL
);

-- Campaign state: one row per campaign in this session (arc memory, FR-38).
CREATE TABLE campaign_state (
    campaign_slug         TEXT PRIMARY KEY,
    current_chapter_id    TEXT NOT NULL DEFAULT '',
    completed_chapter_ids TEXT NOT NULL DEFAULT '[]',
    scars                 TEXT NOT NULL DEFAULT '[]',
    standings             TEXT NOT NULL DEFAULT '{}',
    plot_threads          TEXT NOT NULL DEFAULT '[]',
    cliffhanger           TEXT,
    updated_at            TEXT NOT NULL
);

-- Staging jobs (preview -> confirm-token apply) and full resets.
CREATE TABLE staging_jobs (
    id          TEXT PRIMARY KEY,
    module_slug TEXT NOT NULL,
    state       TEXT NOT NULL DEFAULT 'pending',
    progress    REAL NOT NULL DEFAULT 0,
    error       TEXT,
    started_at  TEXT NOT NULL,
    finished_at TEXT
);

-- Confirm tokens issued by preview, consumed by apply (FR-11). Single-use.
CREATE TABLE staging_tokens (
    token       TEXT PRIMARY KEY,
    module_slug TEXT NOT NULL,
    scar_ids    TEXT NOT NULL DEFAULT '[]',
    changes     TEXT NOT NULL DEFAULT '[]',
    namespaces  TEXT NOT NULL DEFAULT '[]',
    warnings    TEXT NOT NULL DEFAULT '[]',
    created_at  TEXT NOT NULL,
    consumed    INTEGER NOT NULL DEFAULT 0
);

-- Idempotency-Key dedup for mutating POSTs (24h). Stores the replayed response.
CREATE TABLE idempotency_keys (
    key          TEXT PRIMARY KEY,
    method       TEXT NOT NULL,
    path         TEXT NOT NULL,
    request_hash TEXT NOT NULL DEFAULT '',
    status_code  INTEGER NOT NULL,
    response     TEXT NOT NULL DEFAULT '',
    content_type TEXT NOT NULL DEFAULT 'application/json',
    created_at   TEXT NOT NULL
);

CREATE INDEX idx_idempotency_created ON idempotency_keys(created_at);

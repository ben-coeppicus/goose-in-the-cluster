-- Core identity: the session singleton (FR-75: the operator IS the session),
-- players with held seats (FR-77), bearer tokens and flocks.
-- IDs are ULIDs (TEXT); timestamps are RFC3339 UTC (TEXT); JSON documents are TEXT.

CREATE TABLE session (
    id                TEXT PRIMARY KEY,
    phase             TEXT NOT NULL DEFAULT 'lobby',
    cluster_path      TEXT NOT NULL DEFAULT 'byo',
    hardening         TEXT NOT NULL DEFAULT 'standard',
    created_at        TEXT NOT NULL,
    ended_at          TEXT,
    name              TEXT NOT NULL DEFAULT '',
    language          TEXT NOT NULL DEFAULT 'en',
    allow_spectators  INTEGER NOT NULL DEFAULT 1,
    rules_mode        TEXT NOT NULL DEFAULT 'coop',
    active_run_id     TEXT,
    metrics_consent   TEXT NOT NULL DEFAULT 'unset',
    metrics_chosen_at TEXT,
    metrics_chosen_by TEXT,
    operator_version  TEXT NOT NULL DEFAULT '',
    host_player_id    TEXT,
    join_code         TEXT NOT NULL,
    host_key_hash     TEXT NOT NULL
);

CREATE TABLE flocks (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    home_namespaces TEXT NOT NULL DEFAULT '[]',
    active_run_id   TEXT,
    created_at      TEXT NOT NULL
);

CREATE TABLE players (
    id               TEXT PRIMARY KEY,
    display_name     TEXT NOT NULL,
    role             TEXT NOT NULL DEFAULT 'intern',
    flock_id         TEXT REFERENCES flocks(id) ON DELETE SET NULL,
    connection       TEXT NOT NULL DEFAULT 'online',
    seat_held        INTEGER NOT NULL DEFAULT 1,
    appearance       TEXT NOT NULL DEFAULT '',
    muted            INTEGER NOT NULL DEFAULT 0,
    mute_until       TEXT,
    language         TEXT NOT NULL DEFAULT 'en',
    joined_at        TEXT NOT NULL,
    last_seen_at     TEXT NOT NULL,
    goose_rank       TEXT NOT NULL DEFAULT 'intern-goose',
    career_points    INTEGER NOT NULL DEFAULT 0,
    is_host          INTEGER NOT NULL DEFAULT 0,
    reputation       INTEGER NOT NULL DEFAULT 0,
    mentor_sessions  INTEGER NOT NULL DEFAULT 0,
    learner_sessions INTEGER NOT NULL DEFAULT 0,
    unlocks          TEXT NOT NULL DEFAULT '[]',
    oidc_sub         TEXT
);

CREATE INDEX idx_players_flock ON players(flock_id);
CREATE UNIQUE INDEX idx_players_oidc_sub ON players(oidc_sub);

CREATE TABLE tokens (
    token_hash TEXT PRIMARY KEY,
    principal  TEXT NOT NULL,
    player_id  TEXT REFERENCES players(id) ON DELETE CASCADE,
    label      TEXT NOT NULL DEFAULT '',
    expires_at TEXT,
    created_at TEXT NOT NULL,
    revoked    INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_tokens_player ON tokens(player_id);

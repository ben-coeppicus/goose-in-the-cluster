-- Local-bound persistence for the player-side background process and CLI.
-- Unlike the operator DB (session-lifetime, FR-75), this survives session
-- teardown: the goose profile, join history, and provisioning jobs live on the
-- player's machine (FR-83/84/89). Secrets never live here — they are in the OS
-- keychain.

-- Provisioning jobs (FR-112): preview -> provision -> ready -> destroy.
CREATE TABLE provision_jobs (
    id                 TEXT PRIMARY KEY,
    provider           TEXT NOT NULL,
    state              TEXT NOT NULL,
    progress           REAL NOT NULL DEFAULT 0,
    stage              TEXT NOT NULL DEFAULT '',
    spec               TEXT NOT NULL DEFAULT '{}',
    confirmation_token TEXT NOT NULL DEFAULT '',
    stack_name         TEXT NOT NULL DEFAULT '',
    kubeconfig_path    TEXT NOT NULL DEFAULT '',
    cluster_ref        TEXT NOT NULL DEFAULT '{}',
    error              TEXT NOT NULL DEFAULT '',
    created_at         TEXT NOT NULL,
    started_at         TEXT,
    finished_at        TEXT
);

-- Sessions this machine knows about, for seamless rejoin (FR-77). Tokens stay
-- in the OS keychain, keyed by session id.
CREATE TABLE local_sessions (
    session_id   TEXT PRIMARY KEY,
    name         TEXT NOT NULL DEFAULT '',
    operator_url TEXT NOT NULL,
    player_id    TEXT NOT NULL DEFAULT '',
    context      TEXT NOT NULL DEFAULT '',
    joined_at    TEXT NOT NULL,
    last_seen_at TEXT NOT NULL,
    ended        INTEGER NOT NULL DEFAULT 0
);

-- The single local-bound goose profile (FR-83/84): career, badges, personal
-- bests, plus campaign continuity and run snapshots for multi-day epics.
CREATE TABLE local_profile (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    display_name    TEXT NOT NULL DEFAULT '',
    language        TEXT NOT NULL DEFAULT 'en',
    career          TEXT NOT NULL DEFAULT '{}',
    badges          TEXT NOT NULL DEFAULT '[]',
    personal_bests  TEXT NOT NULL DEFAULT '[]',
    campaign_states TEXT NOT NULL DEFAULT '[]',
    run_snapshots   TEXT NOT NULL DEFAULT '[]',
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
);
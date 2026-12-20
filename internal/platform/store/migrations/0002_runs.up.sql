-- Runs and everything a run owns: objectives, scores, story, table talk.

CREATE TABLE runs (
    id                TEXT PRIMARY KEY,
    flock_id          TEXT NOT NULL REFERENCES flocks(id),
    module_slug       TEXT NOT NULL,
    module_title      TEXT NOT NULL DEFAULT '',
    frame             TEXT NOT NULL DEFAULT 'coop',
    phase             TEXT NOT NULL DEFAULT 'staging',
    day_index         INTEGER,
    started_at        TEXT NOT NULL,
    ended_at          TEXT,
    paused            INTEGER NOT NULL DEFAULT 0,
    solo              INTEGER NOT NULL DEFAULT 0,
    settings          TEXT NOT NULL DEFAULT '{}',
    chaos             TEXT NOT NULL DEFAULT '{}',
    director_state    TEXT NOT NULL DEFAULT '{}',
    campaign_slug     TEXT,
    chapter_id        TEXT,
    current_beat_id   TEXT,
    narrator_mood     TEXT NOT NULL DEFAULT 'calm',
    scoring_variant   TEXT,
    skin              TEXT,
    modifiers         TEXT NOT NULL DEFAULT '{}',
    chaos_packs       TEXT NOT NULL DEFAULT '[]',
    story_cursor      TEXT NOT NULL DEFAULT '{}',
    debrief_available INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_runs_flock ON runs(flock_id);
CREATE INDEX idx_runs_phase ON runs(phase);

-- Per-run participant snapshot: role at join, hint usage (FR-51 hints recorded).
CREATE TABLE run_players (
    run_id     TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id  TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    role       TEXT NOT NULL,
    hints_used INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (run_id, player_id)
);

CREATE TABLE objectives (
    id                TEXT PRIMARY KEY,
    run_id            TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    title             TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',
    verb              TEXT NOT NULL,
    verification      TEXT NOT NULL DEFAULT 'monitoring',
    state             TEXT NOT NULL DEFAULT 'pending',
    progress          REAL NOT NULL DEFAULT 0,
    weight            REAL NOT NULL DEFAULT 1,
    scope             TEXT NOT NULL DEFAULT 'flock',
    assignee_player_id TEXT REFERENCES players(id) ON DELETE SET NULL,
    assigned_role_ids TEXT NOT NULL DEFAULT '[]',
    concepts          TEXT NOT NULL DEFAULT '[]',
    secret            INTEGER NOT NULL DEFAULT 0,
    verified_at       TEXT,
    evidence          TEXT NOT NULL DEFAULT '[]',
    check_spec        TEXT NOT NULL DEFAULT '{}'
);

CREATE INDEX idx_objectives_run ON objectives(run_id);

-- Raw dimension scores per player per run; weights come from the module.
CREATE TABLE scores (
    run_id     TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id  TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    dimension  TEXT NOT NULL,
    raw        REAL NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (run_id, player_id, dimension)
);

-- Host adjudication audit (FR-33).
CREATE TABLE score_adjustments (
    id        TEXT PRIMARY KEY,
    run_id    TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    dimension TEXT NOT NULL,
    delta     REAL NOT NULL,
    reason    TEXT NOT NULL,
    author_id TEXT NOT NULL,
    at        TEXT NOT NULL
);

CREATE TABLE beats (
    id          TEXT PRIMARY KEY,
    run_id      TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    ord         INTEGER NOT NULL,
    title       TEXT NOT NULL,
    kind        TEXT NOT NULL DEFAULT 'scripted',
    body        TEXT NOT NULL DEFAULT '',
    revealed_at TEXT,
    choices     TEXT NOT NULL DEFAULT '[]'
);

CREATE INDEX idx_beats_run ON beats(run_id, ord);

CREATE TABLE narrator_lines (
    id           TEXT PRIMARY KEY,
    run_id       TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    speaker      TEXT NOT NULL DEFAULT 'honkbert',
    character_id TEXT,
    text         TEXT NOT NULL,
    tone         TEXT NOT NULL DEFAULT 'warm',
    at           TEXT NOT NULL
);

CREATE INDEX idx_narrator_run ON narrator_lines(run_id, at);

CREATE TABLE declarations (
    id               TEXT PRIMARY KEY,
    run_id           TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id        TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    kind             TEXT NOT NULL,
    text             TEXT NOT NULL,
    target_player_id TEXT,
    choice_id        TEXT,
    evidence         TEXT NOT NULL DEFAULT '[]',
    status           TEXT NOT NULL DEFAULT 'recorded',
    response         TEXT,
    at               TEXT NOT NULL
);

CREATE INDEX idx_declarations_run ON declarations(run_id, at);

CREATE TABLE hints (
    id           TEXT PRIMARY KEY,
    run_id       TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id    TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    objective_id TEXT,
    level        INTEGER NOT NULL DEFAULT 1,
    text         TEXT NOT NULL,
    at           TEXT NOT NULL
);

CREATE INDEX idx_hints_run ON hints(run_id, at);

CREATE TABLE messages (
    id           TEXT PRIMARY KEY,
    run_id       TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id    TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    display_name TEXT NOT NULL,
    channel      TEXT NOT NULL DEFAULT 'table',
    text         TEXT NOT NULL,
    deleted      INTEGER NOT NULL DEFAULT 0,
    at           TEXT NOT NULL
);

CREATE INDEX idx_messages_run ON messages(run_id, at);

CREATE TABLE votes (
    run_id     TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    voter_id   TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    accused_id TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    reason     TEXT NOT NULL DEFAULT '',
    at         TEXT NOT NULL,
    PRIMARY KEY (run_id, voter_id)
);

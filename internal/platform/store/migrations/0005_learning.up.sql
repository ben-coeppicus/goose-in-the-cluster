-- Player progression & learning. Career lives here during the session and is
-- exported back to the local-bound profile (FR-35/84); it is session-lifetime.

CREATE TABLE badge_awards (
    player_id   TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    badge_id    TEXT NOT NULL,
    awarded_at  TEXT NOT NULL,
    run_id      TEXT,
    evidence    TEXT NOT NULL DEFAULT '[]',
    PRIMARY KEY (player_id, badge_id)
);

CREATE TABLE personal_bests (
    player_id   TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    module_slug TEXT NOT NULL,
    score       REAL NOT NULL DEFAULT 0,
    achieved_at TEXT NOT NULL,
    run_id      TEXT,
    PRIMARY KEY (player_id, module_slug)
);

-- Saboteur secret objectives are rows in objectives (secret=1, assignee set);
-- no separate table — one source of truth for verification and progress.

CREATE TABLE ability_grants (
    player_id   TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    ability_id  TEXT NOT NULL,
    kind        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    uses_left   INTEGER,
    PRIMARY KEY (player_id, ability_id)
);

CREATE TABLE role_requests (
    id             TEXT PRIMARY KEY,
    player_id      TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    current_role   TEXT,
    requested_role TEXT NOT NULL,
    reason         TEXT NOT NULL DEFAULT '',
    state          TEXT NOT NULL DEFAULT 'pending',
    at             TEXT NOT NULL
);

CREATE INDEX idx_role_requests_state ON role_requests(state);

CREATE TABLE mentorships (
    id           TEXT PRIMARY KEY,
    mentor_id    TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    learner_id   TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    objective_id TEXT,
    cross_flock  INTEGER NOT NULL DEFAULT 0,
    state        TEXT NOT NULL DEFAULT 'active',
    handoffs     INTEGER NOT NULL DEFAULT 0,
    at           TEXT NOT NULL
);

CREATE TABLE mentorship_handoffs (
    id            TEXT PRIMARY KEY,
    mentorship_id TEXT NOT NULL REFERENCES mentorships(id) ON DELETE CASCADE,
    objective_id  TEXT NOT NULL,
    note          TEXT NOT NULL DEFAULT '',
    at            TEXT NOT NULL
);

CREATE TABLE quiz_answers (
    id          TEXT PRIMARY KEY,
    run_id      TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    player_id   TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    phase       TEXT NOT NULL,
    answers     TEXT NOT NULL DEFAULT '[]',
    score       REAL NOT NULL DEFAULT 0,
    correct     INTEGER NOT NULL DEFAULT 0,
    total       INTEGER NOT NULL DEFAULT 0,
    at          TEXT NOT NULL,
    UNIQUE (run_id, player_id, phase)
);

CREATE TABLE feedback (
    id        TEXT PRIMARY KEY,
    run_id    TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    author_id TEXT NOT NULL,
    player_id TEXT,
    flock_id  TEXT,
    text      TEXT NOT NULL,
    rating    INTEGER,
    at        TEXT NOT NULL
);

CREATE INDEX idx_feedback_run ON feedback(run_id);

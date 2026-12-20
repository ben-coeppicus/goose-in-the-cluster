-- General key/value runtime state that does not warrant its own table:
-- goose avatar states (avatar.state events drive the SVG rig), narrator
-- cursors, and other small singletons.

CREATE TABLE kv_store (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL DEFAULT '{}',
    updated_at TEXT NOT NULL
);

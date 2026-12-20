-- Content: repo-synced declarations cached as JSON documents (the internal
-- content format from pkg/* is a superset of the API projection). Written on
-- sync, read-heavy; slug + source is the natural key.

CREATE TABLE content_sources (
    id           TEXT PRIMARY KEY,
    repo_url     TEXT NOT NULL,
    ref          TEXT,
    kind         TEXT NOT NULL DEFAULT 'community',
    state        TEXT NOT NULL DEFAULT 'syncing',
    last_sync_at TEXT,
    module_count INTEGER NOT NULL DEFAULT 0,
    error        TEXT
);

CREATE TABLE content_modules (
    slug         TEXT NOT NULL,
    source_id    TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    title        TEXT NOT NULL DEFAULT '',
    company_slug TEXT NOT NULL DEFAULT '',
    length_band  TEXT NOT NULL DEFAULT 'medium',
    doc          TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_companies (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    name       TEXT NOT NULL DEFAULT '',
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_roles (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_badges (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_chaos_packs (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_scoring_variants (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_skins (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

CREATE TABLE content_campaigns (
    slug       TEXT NOT NULL,
    source_id  TEXT NOT NULL REFERENCES content_sources(id) ON DELETE CASCADE,
    title      TEXT NOT NULL DEFAULT '',
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, source_id)
);

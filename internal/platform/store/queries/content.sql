-- name: CreateContentSource :one
INSERT INTO content_sources (id, repo_url, ref, kind, state)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetContentSource :one
SELECT * FROM content_sources WHERE id = ?;

-- name: ListContentSources :many
SELECT * FROM content_sources ORDER BY id;

-- name: UpdateContentSourceState :exec
UPDATE content_sources
SET state = ?, last_sync_at = ?, module_count = ?, error = ?
WHERE id = ?;

-- name: DeleteContentSource :exec
DELETE FROM content_sources WHERE id = ?;

-- name: UpsertModule :exec
INSERT INTO content_modules (slug, source_id, title, company_slug, length_band, doc, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET
    title = excluded.title, company_slug = excluded.company_slug,
    length_band = excluded.length_band, doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetModule :one
SELECT * FROM content_modules WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListModules :many
SELECT * FROM content_modules ORDER BY slug;

-- name: DeleteModulesBySource :exec
DELETE FROM content_modules WHERE source_id = ?;

-- name: UpsertCompany :exec
INSERT INTO content_companies (slug, source_id, name, doc, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET
    name = excluded.name, doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetCompany :one
SELECT * FROM content_companies WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListCompanies :many
SELECT * FROM content_companies ORDER BY slug;

-- name: DeleteCompaniesBySource :exec
DELETE FROM content_companies WHERE source_id = ?;

-- name: UpsertRole :exec
INSERT INTO content_roles (slug, source_id, doc, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetRole :one
SELECT * FROM content_roles WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListRoles :many
SELECT * FROM content_roles ORDER BY slug;

-- name: DeleteRolesBySource :exec
DELETE FROM content_roles WHERE source_id = ?;

-- name: UpsertBadge :exec
INSERT INTO content_badges (slug, source_id, doc, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetBadge :one
SELECT * FROM content_badges WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListBadges :many
SELECT * FROM content_badges ORDER BY slug;

-- name: DeleteBadgesBySource :exec
DELETE FROM content_badges WHERE source_id = ?;

-- name: UpsertChaosPack :exec
INSERT INTO content_chaos_packs (slug, source_id, doc, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetChaosPack :one
SELECT * FROM content_chaos_packs WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListChaosPacks :many
SELECT * FROM content_chaos_packs ORDER BY slug;

-- name: DeleteChaosPacksBySource :exec
DELETE FROM content_chaos_packs WHERE source_id = ?;

-- name: UpsertScoringVariant :exec
INSERT INTO content_scoring_variants (slug, source_id, doc, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetScoringVariant :one
SELECT * FROM content_scoring_variants WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListScoringVariants :many
SELECT * FROM content_scoring_variants ORDER BY slug;

-- name: DeleteScoringVariantsBySource :exec
DELETE FROM content_scoring_variants WHERE source_id = ?;

-- name: UpsertSkin :exec
INSERT INTO content_skins (slug, source_id, doc, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetSkin :one
SELECT * FROM content_skins WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListSkins :many
SELECT * FROM content_skins ORDER BY slug;

-- name: DeleteSkinsBySource :exec
DELETE FROM content_skins WHERE source_id = ?;

-- name: UpsertCampaign :exec
INSERT INTO content_campaigns (slug, source_id, title, doc, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (slug, source_id) DO UPDATE SET
    title = excluded.title, doc = excluded.doc, updated_at = excluded.updated_at;

-- name: GetCampaign :one
SELECT * FROM content_campaigns WHERE slug = ? ORDER BY source_id LIMIT 1;

-- name: ListCampaigns :many
SELECT * FROM content_campaigns ORDER BY slug;

-- name: DeleteCampaignsBySource :exec
DELETE FROM content_campaigns WHERE source_id = ?;

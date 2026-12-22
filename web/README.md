# web/ — the GOOSE web workspace

pnpm workspace with the three SvelteKit apps and their shared packages, per
`doc/architecture.md`.

## Layout

| Path                    | What it is                                                                                                                          |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `app/goose-player`      | Personal, guided-progression app on localhost (FR-108). SPA: `ssr = false`, static build with fallback. Port **5173**.              |
| `app/goose-stage`       | Cinematic, read-only big-screen presentation (FR-109). SPA like player. Port **5174**.                                              |
| `app/goose-doc`         | Docs-by-topic + marketing site (FR-94, FR-101). Fully prerendered SSG with localized URLs. Port **5175**.                           |
| `package/ui`            | `@goose/ui` — daisyUI-based shared components (theme toggle, locale switcher) + light/dark theme logic.                             |
| `package/motion-grafik` | `@goose/motion-grafik` — code-defined 2D flat-vector geese (SVG cutout rig, CSS mood loops + GSAP), flock, static fallback.         |
| `package/auth`          | `@goose/auth` — local-bound profile provider; OIDC seam for later.                                                                  |
| `package/api`           | `@goose/api` — generated types + typed client (openapi-fetch) + SSE subscription for the operator API. Regenerate: `task generate`. |

Shared packages export **source** (`.svelte`/`.ts`) — the apps' Vite pipelines
compile them; no per-package build step. Versions are centralized in the
`catalog:` of `pnpm-workspace.yaml`.

## Commands (from `web/`, or `task web:<name>` from the repo root)

```sh
pnpm install        # once
pnpm dev            # all three apps in parallel
pnpm build          # static builds → app/*/build (embedded into Go binaries later)
pnpm check          # paraglide compile + svelte-kit sync + svelte-check / tsc
pnpm lint           # eslint
pnpm format         # prettier
pnpm test           # vitest (shared packages)
pnpm e2e            # playwright smoke tests, video always recorded → test-results/
```

First e2e run needs browsers: `pnpm exec playwright install chromium`.

## i18n (Paraglide JS)

Six launch locales: `en` (base), `de`, `fr`, `es`, `zh-Hant`, `zh-Hans`.
Each app owns `messages/*.json` + `project.inlang/settings.json`; the compiler
emits typed message functions to `src/lib/paraglide` (gitignored, regenerated
on dev/build/check).

- **player / stage**: `['cookie', 'baseLocale']` — personal localhost apps,
  no localized URLs; `setLocale()` reloads.
- **doc**: `['url', 'cookie', 'baseLocale']` — SEO-friendly `/de/…` URLs;
  the link-based locale switcher lets SvelteKit prerender every locale.

Community translators edit the JSON files directly (FR-98).

> **Gotcha:** the inlang `pathPattern` must use `{languageTag}` (not `{locale}`)
> to match `@inlang/plugin-json@4`. A wrong placeholder compiles "successfully"
> but yields an **empty** message catalog — every `m.*()` call then becomes
> `void 0` at runtime. If translations vanish, check this first.

## Notes & next steps

- SvelteKit **3**: config lives in `vite.config.ts` (`sveltekit({ adapter, … })`),
  `#lib` subpath imports, tsconfig extends `$app/tsconfig`. No `svelte.config.js`.
- The Paraglide compiler fetches its inlang plugin from jsDelivr on first
  compile (cached afterwards).
- The geese are a code-defined SVG rig (`motion-grafik/src/lib/rig/`): parts,
  palettes and mood clips live in TypeScript, rendered as nested SVG cutouts.
  Add a role by adding an accessory set + palette; no binary art assets.
- `@goose/api` is wired to the bundled OpenAPI artifact (`api/dist/openapi.yaml`):
  generated types in `src/gen/schema.ts`, `createGooseApi()` wraps them with
  openapi-fetch and an SSE subscription (`subscribeEvents`). After spec
  changes run `task generate` from the repo root and commit the result.
- Playwright video is the seed of the required marketing recordings
  (doc/architecture.md → marketing recording).

## Running against the real game (`task dev`)

From the repo root, `task dev` runs the operator, two daemons and these apps
together (doc/development.md → _Local development_). The apps call the API
**same-origin** via `createSameOriginApi()` from `@goose/api`; in dev Vite
proxies `/api`:

- goose-player → the player daemon (`GOOSE_DEV_DAEMON`, default `http://127.0.0.1:17777`);
- goose-stage → the operator (`GOOSE_DEV_OPERATOR`, default `http://127.0.0.1:18080`),
  with a read-only view token injected from `.dev/view-token` (or
  `GOOSE_DEV_VIEW_TOKEN`) — the browser never holds a credential.

goose-stage builds with `base: '/stage'` (the operator serves it there); `pnpm dev`
serves at `/`. goose-doc does the same with `/doc` (`app/goose-doc/build-tools/base.ts`).

## goose-doc

Prerendered docs: Markdown per locale (mdsvex) plus pages generated from `content/official`.

- **Pages** live in `app/goose-doc/src/content/<locale>/<section>/<page>.md`. English is complete;
  other locales fall back to English with a "not yet translated" banner. Authoring conventions
  (frontmatter, links, callouts, tabs, steps, media slots) are in `app/goose-doc/src/content/README.md`.
- **Catalog** (modules, companies, roles, badges, campaigns) is read from `content/official` through an
  allow-list (`src/lib/catalog.server.ts`). Free text is cut to its first paragraph and story data
  (beats, objectives, saboteur and twist details) is never published; a test guards this.
- **UI strings** are in `app/goose-doc/messages/<locale>.json` (Paraglide). Translate a page by copying it
  to the same path under your locale; `pnpm --filter @goose/doc i18n:report` lists what is missing.
- **Checks:** `pnpm --filter @goose/doc content:check` compiles every page and verifies internal links.
- **Build:** `pnpm --filter @goose/doc build` (Vite, optional sitemap, then Pagefind search index).
  Set `GOOSE_DOC_SITE_URL` to also emit hreflang, canonical URLs and `sitemap.xml`.
- **Preview like the operator:** `node app/goose-doc/build-tools/serve-build.mjs 5176`, then open `/doc/`.
  The operator itself serves the embedded build with clean URLs and a real 404
  (`internal/feature/api/web.go`).

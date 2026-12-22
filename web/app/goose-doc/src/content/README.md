# Writing goose-doc pages

Pages are Markdown files: `src/content/<locale>/<section>/<page>.md`. English
(`en`) is canonical; another locale overrides a page by shipping the same path,
and anything it has not translated falls back to English with a banner.

Sections (folder names, in sidebar order): `get-started`, `play`, `world`,
`run-extend`. A section's landing page is `<section>/index.md`. Keep pages flat
inside a section (no sub-folders). The `world` section also has generated pages
(companies, modules, roles, badges, campaigns) from `content/official`; do not
write those by hand.

## Frontmatter

```yaml
---
title: Short page title          # required, also the sidebar label
summary: One sentence for search results and the page lede.
order: 3                         # position in its section; the index page leads
hidden: true                     # optional: keep the page but leave it out of the sidebar
---
```

Use `##` and `###` for headings. The page title is the `h1`; never write one
in the body.

## Links

Link with root-relative paths and no base or locale: `[Roles](/world/roles)`,
`[Install](/get-started/install)`, `[Scoring](/play/scoring#the-six-dimensions)`.
The build adds `/doc` and the locale prefix. `pnpm content:check` fails on a
link to a page that does not exist.

## Gotchas (mdsvex)

- Curly braces in prose are Svelte expressions. Write `&#123;` and `&#125;`, or
  put the text in backticks or a code fence.
- A bare `<name>` in prose is an HTML tag. Put placeholders in backticks:
  `` `<pod-name>` ``.
- Blank line before and after every directive block.

## Components

Callouts (`note`, `tip`, `warning`, `caution`); an optional `[Title]` replaces
the default label:

```md
:::note
Plain note.
:::

:::warning[Disposable clusters only]
Custom title.
:::
```

Numbered steps (a normal ordered list inside):

```md
:::steps
1. Do the first thing.
2. Do the second thing.
:::
```

Tabs. Use four colons on the outer fence so the inner `:::tab` fences nest:

```md
::::tabs
:::tab(title="Option A")
Content for A.
:::
:::tab(title="Option B")
Content for B.
:::
::::
```

Media slot for an image, GIF or clip. The `id` is a key in
`src/content/media.json`; an id with no entry shows a "Recording coming soon"
placeholder. Do not invent files. The bracket text is the caption; `alt` is
optional:

```md
::media[The shared stage during a chaos beat](id=stage-chaos, alt="The stage view with a chaos alert")
```

Code: fence with a language (`bash`, `yaml`, `json`, `go`, `typescript`).
Use ` ```shellsession ` with `$ ` prompts for terminal transcripts; it is drawn
as a terminal.

## Check your work

```sh
pnpm content:check      # compiles every page, checks links (fast, no browser)
pnpm i18n:report        # which pages each locale still needs
```

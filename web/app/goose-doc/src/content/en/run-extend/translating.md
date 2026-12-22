---
title: Translating
summary: How to translate a docs page or the app strings through the repository, and how the fallback to English works.
order: 11
---

goose is translated by its community, through the repository. The six launch locales are:

| Code | Language |
| --- | --- |
| `en` | English (the source) |
| `de` | German |
| `fr` | French |
| `es` | Spanish |
| `zh-Hant` | Traditional Chinese |
| `zh-Hans` | Simplified Chinese |

English is complete. Anything not yet translated falls back to English, with a banner telling the reader so. A partial translation is therefore always welcome and never breaks the site.

## Translate a docs page

:::steps
1. Pick a page from `web/app/goose-doc/src/content/en/`, for example `get-started/install.md`.
2. Copy it to the same path under your locale: `src/content/de/get-started/install.md`.
3. Keep the frontmatter **keys** (`title`, `summary`, `order`, and `hidden` if present) exactly as they are, and translate the values of `title` and `summary`. Leave `order` alone.
4. Translate the text. Keep the directives (`:::tip`, `::::tabs`, `:::steps`, `::media[...]`) and the code blocks; translate callout titles and media captions.
5. Keep link targets as they are. Links are root-relative, without locale: `[Install](/get-started/install)`. The site adds the locale prefix for you.
6. Run the checks below and open a pull request.
:::

Do not translate commands, flags, file paths, YAML keys or anything inside a code fence. Translate only the prose and comments.

:::warning[Mdsvex gotchas]
Curly braces in prose are Svelte expressions, and a bare angle-bracket placeholder looks like an HTML tag. Put them in backticks, or write braces as `&#123;` and `&#125;`. Leave a blank line before and after every directive block.
:::

## Translate the app strings

The apps keep their interface text in JSON files, one per locale: `web/app/<app>/messages/<locale>.json`, for example `web/app/goose-doc/messages/de.json` and `web/app/goose-player/messages/de.json`. Keep the keys, translate the values, and leave placeholders (for example parameter names inside braces) untouched.

goose-doc uses localized URLs such as `/doc/de/...`. goose-player and goose-stage are personal and shared screens that pick a language by cookie rather than by URL.

## Check your work

From `web/app/goose-doc`:

```bash
pnpm i18n:report            # how many pages each locale has translated
pnpm i18n:report --verbose  # and which pages are still missing
pnpm content:check          # compiles every page and checks links
```

`content:check` is quick and needs no browser. It fails on a broken link or a page that does not compile.

## Keep the tone

The English text is plain and a bit dry, with the occasional goose joke. Translate the meaning first and the humor second. Where a joke does not survive translation, write a different, shorter one or drop it. Clarity wins.

## Narrative content

Story content (briefings, hints, debriefs) is a separate matter from the docs: the API serves narrative by `Accept-Language`. Localizing narrative and the CLI's own messages is part of the wider localization work.

:::note[Status]
English is the only complete locale today. Translation of the docs and the apps is tracked in the roadmap under localization. Set your language for the game with `goose config language de`.
:::

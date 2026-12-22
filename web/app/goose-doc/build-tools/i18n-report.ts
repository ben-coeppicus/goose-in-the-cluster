// Lists the pages each non-English locale has not translated yet (FR-98).
// Run: pnpm i18n:report   (Node strips the types; no build step needed).
import { readFileSync } from 'node:fs';
import { untranslated, allSlugs } from '../src/lib/content.server.ts';

const settings = JSON.parse(readFileSync('project.inlang/settings.json', 'utf8')) as {
	locales: string[];
};
const total = allSlugs().length;
const missing = untranslated(settings.locales);

console.log(`goose-doc translation status (${total} English pages)`);
for (const [locale, slugs] of Object.entries(missing)) {
	const done = total - slugs.length;
	console.log(`  ${locale.padEnd(8)} ${done}/${total} translated`);
	if (process.argv.includes('--verbose')) for (const s of slugs) console.log(`    - ${s}`);
}

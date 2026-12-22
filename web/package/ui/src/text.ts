const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [
	['day', 86_400],
	['hour', 3_600],
	['minute', 60],
	['second', 1]
];

/** "4 minutes ago" in the given locale; empty for a missing or invalid time. */
export function timeAgo(iso: string | undefined, nowMs: number, locale: string): string {
	const then = iso ? Date.parse(iso) : NaN;
	if (Number.isNaN(then)) return '';
	const seconds = Math.max(0, Math.round((nowMs - then) / 1000));
	const [unit, size] = UNITS.find(([, s]) => seconds >= s) ?? UNITS[UNITS.length - 1];
	return new Intl.RelativeTimeFormat(locale, { numeric: 'always' }).format(
		-Math.floor(seconds / size),
		unit
	);
}

/** First paragraph of a markdown text as one plain line, cut at a word when longer than `max`. */
export function excerpt(markdown: string, max = 220): string {
	const first = markdown
		.replace(/```[\s\S]*?(```|$)/g, '\n\n')
		.trim()
		.split(/\n\s*\n/)[0];
	const plain = first.replace(/[*_`]/g, '').replace(/\s+/g, ' ').trim();
	if (plain.length <= max) return plain;
	const cut = plain.slice(0, max);
	return cut.slice(0, cut.lastIndexOf(' ') > 0 ? cut.lastIndexOf(' ') : max).trimEnd() + '…';
}

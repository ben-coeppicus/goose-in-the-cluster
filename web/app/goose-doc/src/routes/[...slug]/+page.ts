import { error } from '@sveltejs/kit';

const modules = import.meta.glob('/src/content/**/*.md');

export async function load({ data }) {
	const load = modules[data.module];
	if (!load) error(500, `no content module for ${data.module}`);
	const mod = (await load()) as { default: import('svelte').Component };
	return { ...data, Content: mod.default };
}

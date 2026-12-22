// Directive components for Markdown pages. Names are the directive names an
// author writes: `:::note`, `:::steps`, `::::tabs` + `:::tab(title="macOS")`,
// and the leaf `::media[Caption](id=reel)`. Add the name to build-tools/directives.ts too.
export { default as note } from './Note.svelte';
export { default as tip } from './Tip.svelte';
export { default as warning } from './Warning.svelte';
export { default as caution } from './Caution.svelte';
export { default as steps } from './Steps.svelte';
export { default as tabs } from './Tabs.svelte';
export { default as tab } from './Tab.svelte';
export { default as media } from './Media.svelte';

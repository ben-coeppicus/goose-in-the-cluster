<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import DocPage from '#lib/docs/DocPage.svelte';
	import { copyButtons } from '#lib/docs/copyButtons.js';

	let { data } = $props();
	const page = $derived(data.page);
	const Content = $derived(data.Content);
</script>

<DocPage
	title={page.title}
	summary={page.summary}
	headings={page.headings}
	translated={page.translated}
	editFile={page.file}
>
	<div {@attach copyButtons({ copy: m.copy_code(), copied: m.copied() })}>
		<Content />
	</div>
</DocPage>

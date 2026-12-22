<script lang="ts">
	import { goto } from '$app/navigation';
	import { Search } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { search, type Hit } from '#lib/pagefind.js';

	let dialog = $state<HTMLDialogElement>();
	let input = $state<HTMLInputElement>();
	let query = $state('');
	let hits = $state.raw<Hit[]>([]);
	let selected = $state(0);
	let status = $state<'idle' | 'loading' | 'unavailable'>('idle');
	// Drops answers to queries the user has already typed past.
	let seq = 0;

	export function open() {
		dialog?.showModal();
		input?.focus();
	}

	function oninput() {
		const q = query.trim();
		const mine = ++seq;
		if (!q) {
			hits = [];
			status = 'idle';
			return;
		}
		status = 'loading';
		search(q).then(
			(found) => {
				if (mine !== seq) return;
				hits = found;
				selected = 0;
				status = 'idle';
			},
			() => {
				if (mine === seq) status = 'unavailable';
			}
		);
	}

	function go(hit: Hit | undefined) {
		if (!hit) return;
		dialog?.close();
		// Pagefind URLs are absolute paths below the base, e.g. /doc/de/play/loop.
		goto(hit.url);
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			selected = Math.min(selected + 1, hits.length - 1);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			selected = Math.max(selected - 1, 0);
		} else if (e.key === 'Enter') {
			go(hits[selected]);
		}
	}

	function onwindowkeydown(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			open();
		}
	}
</script>

<svelte:window onkeydown={onwindowkeydown} />

<dialog bind:this={dialog} class="modal modal-top sm:modal-middle" aria-label={m.search_label()}>
	<div class="modal-box w-full max-w-2xl p-0">
		<label class="flex items-center gap-3 border-b border-base-300 px-4 py-3">
			<Search size={18} class="shrink-0 opacity-60" aria-hidden="true" />
			<input
				bind:this={input}
				bind:value={query}
				{oninput}
				{onkeydown}
				type="search"
				class="w-full bg-transparent text-base outline-none [&::-webkit-search-cancel-button]:hidden"
				placeholder={m.search_placeholder()}
				aria-label={m.search_label()}
				autocomplete="off"
				spellcheck="false"
			/>
			<kbd class="kbd kbd-sm">Esc</kbd>
		</label>

		<div class="max-h-[60vh] overflow-y-auto p-2" aria-live="polite">
			{#if status === 'unavailable'}
				<p class="p-4 text-sm text-base-content/70">{m.search_unavailable()}</p>
			{:else if query.trim() && status === 'idle' && hits.length === 0}
				<p class="p-4 text-sm text-base-content/70">{m.search_no_results({ query })}</p>
			{:else}
				<ul>
					{#each hits as hit, i (hit.url)}
						<li>
							<a
								href={hit.url}
								class={['block rounded-field px-3 py-2', i === selected && 'bg-base-200']}
								onclick={(e) => {
									e.preventDefault();
									go(hit);
								}}
								onmousemove={() => (selected = i)}
							>
								<span class="block font-medium">{hit.title}</span>
								<!-- Pagefind returns the excerpt with only <mark> tags; everything else is escaped. -->
								<span
									class="mt-0.5 block text-sm text-base-content/70 [&_mark]:rounded-sm [&_mark]:bg-warning/40 [&_mark]:text-inherit"
								>
									{@html hit.excerpt}
								</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</div>
	<form method="dialog" class="modal-backdrop">
		<button aria-label={m.nav_menu_close()}></button>
	</form>
</dialog>

<script lang="ts" generics="T extends string">
	import { Languages } from '@lucide/svelte';

	let {
		locales,
		current,
		onselect,
		hrefFor,
		label = 'Language',
		placement = 'default'
	}: {
		locales: readonly T[];
		current: T;
		/** Client-side switch (SPA apps): e.g. Paraglide's setLocale. */
		onselect?: (locale: T) => void;
		/** Link-based switch (prerendered apps): href per locale, so SvelteKit crawls every localized page. */
		hrefFor?: (locale: T) => string;
		label?: string;
		/** 'rail': icon-only, popover opens beside a left rail (mirrored in RTL). */
		placement?: 'default' | 'rail';
	} = $props();

	const names: Record<string, string> = {
		en: 'English',
		de: 'Deutsch',
		fr: 'Français',
		es: 'Español',
		'zh-Hant': '繁體中文',
		'zh-Hans': '简体中文'
	};
</script>

<div class={['dropdown dropdown-end', placement === 'rail' && 'dropdown-right rtl:dropdown-left']}>
	<div
		tabindex="0"
		role="button"
		class={[
			'tooltip btn btn-ghost',
			placement === 'rail' ? 'tooltip-right rtl:tooltip-left' : 'tooltip-bottom'
		]}
		data-tip={label}
		aria-label={label}
	>
		<Languages size={18} />
		<span class={['hidden', placement === 'default' && 'sm:inline']}>
			{names[current] ?? current}
		</span>
	</div>
	<ul
		tabindex="0"
		role="menu"
		aria-label={label}
		class="dropdown-content menu z-10 w-44 rounded-box bg-base-100 p-2 shadow"
	>
		{#each locales as locale (locale)}
			<li role="none">
				{#if hrefFor}
					<a
						href={hrefFor(locale)}
						data-sveltekit-reload
						role="menuitem"
						class={{ active: locale === current }}
					>
						{names[locale] ?? locale}
					</a>
				{:else}
					<button
						onclick={() => onselect?.(locale)}
						role="menuitem"
						class={{ active: locale === current }}
					>
						{names[locale] ?? locale}
					</button>
				{/if}
			</li>
		{/each}
	</ul>
</div>

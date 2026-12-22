<script lang="ts">
	let { size = 32, title }: { size?: number; title?: string } = $props();
</script>

<!-- A goose in profile. The silhouette follows currentColor; beak and eye use theme tokens. -->
<svg
	xmlns="http://www.w3.org/2000/svg"
	viewBox="0 0 32 32"
	width={size}
	height={size}
	role={title ? 'img' : undefined}
	aria-hidden={title ? undefined : 'true'}
	aria-label={title}
>
	<!-- White goose with a dark outline so it reads on light and dark rails. -->
	<path
		d="M10 31C7 23 17 21 14.5 13"
		fill="none"
		stroke="currentColor"
		stroke-width="8"
		stroke-linecap="round"
	/>
	<path
		d="M10 31C7 23 17 21 14.5 13"
		fill="none"
		stroke="var(--color-base-100)"
		stroke-width="5.2"
		stroke-linecap="round"
	/>
	<ellipse
		cx="15"
		cy="9.5"
		rx="6.5"
		ry="5.5"
		fill="var(--color-base-100)"
		stroke="currentColor"
		stroke-width="1.4"
	/>
	<path
		fill="var(--color-warning)"
		stroke="currentColor"
		stroke-width="1"
		stroke-linejoin="round"
		d="M19.5 7.8C23 7.6 27 8.8 30 10.5 30.5 11.2 30 11.8 29.4 12 26 13.2 22.5 13.6 19.5 12.8Z"
	/>
	<circle cx="16.8" cy="8" r="1.3" fill="currentColor" />
</svg>

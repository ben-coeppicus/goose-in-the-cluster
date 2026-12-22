<script lang="ts">
	import { onMount } from 'svelte';
	import { GameStatus } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { createGame, gameLabels } from '../lib/game.svelte.js';

	const game = createGame();
	onMount(() => game.start());
</script>

<svelte:head>
	<title>{m.app_title()}</title>
</svelte:head>

<main class="flex flex-1 flex-col items-center justify-center gap-8 p-8">
	<h1 class="text-center text-2xl font-black opacity-60">{m.app_title()}</h1>
	<GameStatus game={game.view.game} offline={game.view.offline} labels={gameLabels()} />
</main>

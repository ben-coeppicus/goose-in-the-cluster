<script lang="ts">
	import { onMount } from 'svelte';
	import { GameStatus } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { clusterEvent, createGame, gameLabels } from '../lib/game.svelte.js';

	const game = createGame();
	onMount(() => game.start());
</script>

<svelte:head>
	<title>{m.app_title()}</title>
</svelte:head>

<main class="flex flex-1 flex-col">
	<h1 class="sr-only">{m.app_title()}</h1>
	<GameStatus
		game={game.view.game}
		offline={game.view.offline}
		event={clusterEvent(game.view.cluster)}
		labels={gameLabels()}
	/>
</main>

<script lang="ts">
	import SportGrid from '$lib/components/SportGrid.svelte';
	import type { SportsEvent, EventsResponse } from '$lib/types';

	let events = $state<SportsEvent[]>([]);
	let loading = $state(false);
	let error = $state('');
	let loaded = $state(false);

	async function loadEvents() {
		loading = true;
		error = '';
		try {
			const response = await fetch('http://localhost:8080/api/events/');
			if (!response.ok) throw new Error(`HTTP ${response.status}`);
			const body: EventsResponse = await response.json();
			events = body.data;
			loaded = true;
		} catch (err) {
			error = (err as Error).message;
		} finally {
			loading = false;
		}
	}

	// auto-load on mount
	loadEvents();
</script>

<svelte:head>
	<title>SportLibre</title>
</svelte:head>

<header class="header">
	<div class="header-inner">
		<h1 class="logo">SPORT<span class="logo-accent">LIBRE</span></h1>
		<p class="tagline">free sports streams</p>
	</div>
</header>

<main>
	{#if !loaded && !error}
		<div class="status">loading events...</div>
	{:else if error}
		<div class="status error">
			<p>failed to load: {error}</p>
			<button class="retry-btn" onclick={loadEvents}>retry</button>
		</div>
	{:else if events.length === 0}
		<div class="status">no events available right now</div>
	{:else}
		<SportGrid {events} />
	{/if}
</main>

<style>
	:global(body) {
		margin: 0;
		background: #fff;
		color: #111;
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
	}

	.header {
		background: #111;
		color: #fff;
		padding: 20px 16px;
		border-bottom: 3px solid #333;
	}
	.header-inner {
		max-width: 1100px;
		margin: 0 auto;
	}
	.logo {
		font-size: 28px;
		font-weight: 900;
		letter-spacing: 3px;
		margin: 0;
		text-transform: uppercase;
	}
	.logo-accent {
		color: #4ecdc4;
	}
	.tagline {
		font-size: 11px;
		color: #888;
		text-transform: uppercase;
		letter-spacing: 2px;
		margin: 4px 0 0 0;
	}

	main {
		padding: 24px 0 48px 0;
	}

	.status {
		text-align: center;
		padding: 60px 20px;
		font-size: 14px;
		color: #888;
		text-transform: uppercase;
		letter-spacing: 1px;
	}
	.error {
		color: #8b0000;
	}
	.retry-btn {
		margin-top: 12px;
		background: #111;
		color: #fff;
		border: none;
		padding: 8px 20px;
		font-size: 12px;
		text-transform: uppercase;
		letter-spacing: 1px;
		cursor: pointer;
		font-family: inherit;
	}
	.retry-btn:hover {
		background: #333;
	}
</style>

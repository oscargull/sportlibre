<script lang="ts">
	import StreamPlayer from '$lib/components/StreamPlayer.svelte';
	import MatchBar from '$lib/components/MatchBar.svelte';
	import type { SportsEvent, EventsResponse, ResolveResponse } from '$lib/types';
	import { page } from '$app/state';

	let status = $state('resolving stream...');
	let streamURL = $state('');
	let events = $state<SportsEvent[]>([]);
	let currentTitle = $state('');

	const playerURL = $derived(new URL(page.url.searchParams.get('url') ?? '', location.origin));
	const canResolve = $derived(playerURL.protocol === 'https:' && playerURL.hostname !== '');

	// load event list for the match bar
	async function loadEvents() {
		try {
			const res = await fetch('http://localhost:8080/api/events/');
			if (!res.ok) return;
			const body: EventsResponse = await res.json();
			events = body.data.filter((e) => e.streams.length > 0);
		} catch {}
	}

	$effect(() => {
		currentTitle = page.url.searchParams.get('title') ?? '';
	});

	$effect(() => {
		if (!canResolve) {
			status = 'error: a valid https stream URL is required';
			return;
		}
		resolveStream(playerURL.toString());
	});

	loadEvents();

	async function resolveStream(playerPageURL: string) {
		status = 'resolving stream...';
		streamURL = '';
		try {
			const response = await fetch('http://localhost:8080/api/resolve/', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ url: playerPageURL })
			});
			if (!response.ok) {
				const body = await response.json();
				throw new Error(body.data || `HTTP ${response.status}`);
			}
			const body: ResolveResponse = await response.json();
			streamURL = body.data.url;
			status = 'loading stream...';
		} catch (err) {
			status = `error: ${(err as Error).message}`;
		}
	}

	function handleSelect(ev: SportsEvent) {
		const firstStream = ev.streams[0]?.url;
		if (!firstStream) return;
		currentTitle = ev.title;
		const watchUrl = `/watch?url=${encodeURIComponent(firstStream)}&title=${encodeURIComponent(ev.title)}`;
		window.location.href = watchUrl;
	}
</script>

<svelte:head>
	<title>{currentTitle || 'Watch'} - SportLibre</title>
</svelte:head>

<div class="watch-layout">
	{#if events.length > 0}
		<MatchBar {events} {currentTitle} onselect={handleSelect} />
	{/if}

	<div class="player-area">
		{#if streamURL}
			<StreamPlayer src={streamURL} onstatus={(s) => (status = s)} />
		{:else}
			<div class="player-placeholder">
				<p>{status}</p>
			</div>
		{/if}
	</div>

	<div class="watch-info">
		{#if currentTitle}
			<h2 class="watch-title">{currentTitle}</h2>
		{/if}
		<p class="watch-status">{status}</p>
	</div>
</div>

<style>
	:global(body) {
		margin: 0;
		background: #0a0a0a;
		color: #eee;
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
	}

	.watch-layout {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
	}

	.player-area {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 0;
	}

	.player-placeholder {
		width: 100%;
		max-width: 960px;
		aspect-ratio: 16 / 9;
		background: #111;
		display: flex;
		align-items: center;
		justify-content: center;
		color: #666;
		font-size: 14px;
		text-transform: uppercase;
		letter-spacing: 1px;
	}

	.watch-info {
		padding: 12px 20px;
		background: #111;
		border-top: 1px solid #222;
	}
	.watch-title {
		font-size: 16px;
		font-weight: 700;
		margin: 0 0 2px 0;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}
	.watch-status {
		font-size: 11px;
		color: #666;
		margin: 0;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}
</style>

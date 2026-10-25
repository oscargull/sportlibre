<script lang="ts">
	import StreamPlayer from '$lib/components/StreamPlayer.svelte';
	import MatchBar from '$lib/components/MatchBar.svelte';
	import type { SportsEvent, EventsResponse, ResolveResponse } from '$lib/types';
	import { page } from '$app/state';

	let status = $state('resolving stream...');
	let streamURL = $state('');
	let events = $state<SportsEvent[]>([]);
	let currentTitle = $state('');
	let activeURL = $state(page.url.searchParams.get('url') ?? '');

	const canResolve = $derived.by(() => {
		try {
			const u = new URL(activeURL, location.origin);
			return u.protocol === 'https:' && u.hostname !== '';
		} catch {
			return false;
		}
	});

	// the event the active link belongs to; its full stream list feeds the switch buttons
	const currentEvent = $derived(
		events.find((e) => e.streams.some((s) => s.url === activeURL)) ??
			events.find((e) => e.title === currentTitle)
	);

	// short button label per stream: channel path segment, host when it repeats
	const streamLabels = $derived.by(() => {
		const labels = new Map<string, string>();
		if (!currentEvent) return labels;
		const counts = new Map<string, number>();
		for (const s of currentEvent.streams) {
			let label = s.url;
			try {
				const u = new URL(s.url);
				label = u.pathname.split('/').filter(Boolean).pop() ?? u.hostname;
			} catch {}
			labels.set(s.url, label);
			counts.set(label, (counts.get(label) ?? 0) + 1);
		}
		for (const s of currentEvent.streams) {
			const label = labels.get(s.url)!;
			if ((counts.get(label) ?? 0) > 1) {
				try {
					labels.set(s.url, `${label} · ${new URL(s.url).hostname.replace(/^www\./, '')}`);
				} catch {}
			}
		}
		return labels;
	});

	function switchStream(u: string) {
		if (u === activeURL) return;
		activeURL = u;
		const watchUrl = `/watch?url=${encodeURIComponent(u)}&title=${encodeURIComponent(currentTitle)}`;
		history.replaceState(null, '', watchUrl);
	}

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
		resolveStream(activeURL);
	});

	loadEvents();

	let resolveAbort: AbortController | null = null;

	async function resolveStream(playerPageURL: string) {
		resolveAbort?.abort();
		const controller = new AbortController();
		resolveAbort = controller;
		status = 'resolving stream...';
		streamURL = '';
		try {
			const response = await fetch('http://localhost:8080/api/resolve/', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ url: playerPageURL }),
				signal: controller.signal
			});
			if (!response.ok) {
				const body = await response.json();
				throw new Error(body.data || `HTTP ${response.status}`);
			}
			const body: ResolveResponse = await response.json();
			if (controller.signal.aborted) return; // user switched links meanwhile
			streamURL = body.data.url;
			status = 'loading stream...';
		} catch (err) {
			if (controller.signal.aborted) return;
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
		{#if currentEvent && currentEvent.streams.length > 1}
			<div class="stream-links">
				{#each currentEvent.streams as s (s.url)}
					<button
						class="link-btn"
						class:active={s.url === activeURL}
						title={s.url}
						onclick={() => switchStream(s.url)}
					>
						{streamLabels.get(s.url) ?? s.url}
					</button>
				{/each}
			</div>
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
		margin: 0 0 6px 0;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}
	.stream-links {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin: 0 0 8px 0;
	}
	.link-btn {
		background: #2a2a2a;
		color: #ccc;
		border: 1px solid #444;
		padding: 5px 10px;
		font-size: 11px;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.3px;
		cursor: pointer;
		transition: background 0.1s;
		font-family: inherit;
	}
	.link-btn:hover {
		background: #3a3a3a;
		color: #fff;
	}
	.link-btn.active {
		background: #fff;
		color: #000;
		border-color: #fff;
	}
	.watch-status {
		font-size: 11px;
		color: #666;
		margin: 0;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}
</style>

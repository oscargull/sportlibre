<script lang="ts">
	import type { SportsEvent } from '$lib/types';

	let { event }: { event: SportsEvent } = $props();

	function formatTime(iso: string): string {
		const d = new Date(iso);
		return d.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit', hour12: false });
	}

	function sportColor(sport: string): string {
		const s = sport.toLowerCase();
		if (s.includes('football') || s.includes('soccer')) return '#2d5a27';
		if (s.includes('basketball')) return '#b35c00';
		if (s.includes('mma') || s.includes('ufc')) return '#8b0000';
		if (s.includes('boxing')) return '#6b0040';
		if (s.includes('tennis')) return '#c8b200';
		if (s.includes('motogp') || s.includes('racing')) return '#004080';
		if (s.includes('baseball')) return '#003366';
		if (s.includes('hockey')) return '#1a3a4a';
		return '#333333';
	}

	let watchUrl = $derived(
		`/watch?url=${encodeURIComponent(event.streams[0]?.url ?? '')}&title=${encodeURIComponent(event.title)}`
	);
</script>

<a href={watchUrl} target="_blank" rel="noopener noreferrer" class="card" style:border-color={sportColor(event.sport)}>
	<div class="card-header">
		<span class="time">{formatTime(event.start)}</span>
		<span class="stream-count">{event.streams.length} stream{event.streams.length !== 1 ? 's' : ''}</span>
	</div>
	<h3 class="title">{event.title}</h3>
	<p class="competition">{event.competition}</p>
</a>

<style>
	.card {
		display: block;
		border: 2px solid;
		background: #fafafa;
		padding: 12px 14px;
		text-decoration: none;
		color: inherit;
		transition: background 0.1s;
	}
	.card:hover {
		background: #f0f0f0;
	}
	.card-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 6px;
	}
	.time {
		font-family: 'Courier New', Courier, monospace;
		font-size: 13px;
		font-weight: 700;
		color: #555;
	}
	.stream-count {
		font-size: 11px;
		background: #333;
		color: #fff;
		padding: 2px 6px;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}
	.title {
		font-size: 15px;
		font-weight: 700;
		margin: 0 0 4px 0;
		text-transform: uppercase;
		letter-spacing: 0.3px;
		line-height: 1.2;
	}
	.competition {
		font-size: 12px;
		color: #777;
		margin: 0;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}
</style>

<script lang="ts">
	import type { SportsEvent } from '$lib/types';

	let {
		events,
		currentTitle,
		onselect
	}: {
		events: SportsEvent[];
		currentTitle: string;
		onselect: (event: SportsEvent) => void;
	} = $props();
</script>

<nav class="match-bar">
	{#each events as event (event.title + event.start)}
		{@const isActive = event.title === currentTitle}
		<button class="match-chip" class:active={isActive} onclick={() => onselect(event)}>
			<span class="chip-title">{event.title}</span>
		</button>
	{/each}
</nav>

<style>
	.match-bar {
		display: flex;
		gap: 6px;
		padding: 10px 16px;
		background: #1a1a1a;
		overflow-x: auto;
		white-space: nowrap;
		border-bottom: 2px solid #333;
	}
	.match-chip {
		flex-shrink: 0;
		background: #2a2a2a;
		color: #ccc;
		border: 1px solid #444;
		padding: 6px 12px;
		font-size: 12px;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.3px;
		cursor: pointer;
		transition: background 0.1s;
		font-family: inherit;
	}
	.match-chip:hover {
		background: #3a3a3a;
		color: #fff;
	}
	.match-chip.active {
		background: #fff;
		color: #000;
		border-color: #fff;
	}
	.chip-title {
		pointer-events: none;
	}
</style>

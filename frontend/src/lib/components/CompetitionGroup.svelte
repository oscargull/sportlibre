<script lang="ts">
	import type { SportsEvent } from '$lib/types';
	import EventCard from './EventCard.svelte';

	let { competition, events }: { competition: string; events: SportsEvent[] } = $props();

	let sorted = $derived([...events].sort((a, b) => new Date(a.start).getTime() - new Date(b.start).getTime()));
</script>

<section class="group">
	<h2 class="group-title">{competition}</h2>
	<div class="grid">
		{#each sorted as event (event.title + event.start)}
			<EventCard {event} />
		{/each}
	</div>
</section>

<style>
	.group {
		margin-bottom: 28px;
	}
	.group-title {
		font-size: 12px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 1.5px;
		color: #888;
		border-bottom: 2px solid #ddd;
		padding-bottom: 6px;
		margin: 0 0 12px 0;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
		gap: 10px;
	}
</style>

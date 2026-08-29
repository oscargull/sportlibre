<script lang="ts">
	import type { SportsEvent } from '$lib/types';
	import CompetitionGroup from './CompetitionGroup.svelte';

	let { events }: { events: SportsEvent[] } = $props();

	let grouped = $derived.by(() => {
		const bySport = new Map<string, Map<string, SportsEvent[]>>();

		for (const ev of events) {
			const sport = ev.sport || 'Other';
			if (!bySport.has(sport)) bySport.set(sport, new Map());
			const byComp = bySport.get(sport)!;
			if (!byComp.has(ev.competition)) byComp.set(ev.competition, []);
			byComp.get(ev.competition)!.push(ev);
		}

		// sort sports by event count descending
		return [...bySport.entries()]
			.sort((a, b) => {
				const countA = [...a[1].values()].reduce((s, arr) => s + arr.length, 0);
				const countB = [...b[1].values()].reduce((s, arr) => s + arr.length, 0);
				return countB - countA;
			});
	});

	let sportIcons: Record<string, string> = {
		Football: '⚽',
		Soccer: '⚽',
		Basketball: '🏀',
		MMA: '🥊',
		Boxing: '🥊',
		Tennis: '🎾',
		Baseball: '⚾',
		Hockey: '🏒',
		MotoGP: '🏎️',
		'MotoGP/Moto2/Moto3': '🏎️'
	};

	function sportIcon(sport: string): string {
		for (const [key, icon] of Object.entries(sportIcons)) {
			if (sport.toLowerCase().includes(key.toLowerCase())) return icon;
		}
		return '🏆';
	}

	function sportAccent(sport: string): string {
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
</script>

<div class="sport-grid">
	{#each grouped as [sport, byCompetition]}
		{@const totalEvents = [...byCompetition.values()].reduce((s, arr) => s + arr.length, 0)}
		<section class="sport-section">
			<header class="sport-header" style:border-left-color={sportAccent(sport)}>
				<span class="sport-icon">{sportIcon(sport)}</span>
				<div>
					<h1 class="sport-name">{sport}</h1>
					<p class="sport-count">{totalEvents} match{totalEvents !== 1 ? 'es' : ''}</p>
				</div>
			</header>

			{#each [...byCompetition.entries()].sort((a, b) => b[1].length - a[1].length) as [competition, compEvents]}
				<CompetitionGroup {competition} events={compEvents} />
			{/each}
		</section>
	{/each}
</div>

<style>
	.sport-grid {
		max-width: 1100px;
		margin: 0 auto;
		padding: 0 16px;
	}
	.sport-section {
		margin-bottom: 36px;
	}
	.sport-header {
		display: flex;
		align-items: center;
		gap: 12px;
		border-left: 4px solid;
		padding: 10px 16px;
		background: #f5f5f5;
		margin-bottom: 16px;
	}
	.sport-icon {
		font-size: 28px;
	}
	.sport-name {
		font-size: 20px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 1px;
		margin: 0;
	}
	.sport-count {
		font-size: 11px;
		color: #888;
		text-transform: uppercase;
		letter-spacing: 0.5px;
		margin: 2px 0 0 0;
	}
</style>

<script lang="ts">
	interface Stream {
		url: string;
	}
	interface SportsEvent {
		start: string;
		sport: string;
		competition: string;
		title: string;
		streams: Stream[];
	}
	interface EventsResponse {
		status: string;
		data: SportsEvent[];
	}
	let testMessage = $state('waiting for backend...');
	let events = $state<SportsEvent[]>([]);

	async function loadEvents() {
		testMessage = 'loading...';
		try {
			const response = await fetch('http://localhost:8080/api/events/');
			if (!response.ok) {
				throw new Error(`HTTP error ${response.status}`);
			}
			const body: EventsResponse = await response.json();
			events = body.data;
		} catch (error) {
			console.error(error);
			testMessage = `error: ${(error as Error).message}`;
		}
	}
</script>

<main>
	<button class="bg-blue-600 text-white" onclick={loadEvents}>events today</button>

	<p>{testMessage}</p>

	<div class="event-list">
		{#each events as event (`${event.start}-${event.title}`)}
			<div class="event-card">
				<h3>EVENT: {event.title}</h3>
				<h3>COMPETITION: {event.competition}</h3>
				<p>STARTS AT: {event.start}</p>
				<p>SPORT: {event.sport}</p>
				<p>STREAMS:</p>
				<ul>
					{#each event.streams as stream (stream.url)}
						<li>
							<a href={stream.url} target="_blank" rel="noopener noreferrer">
								{stream.url}
							</a>
						</li>
						<a
							class="bg-blue-600 text-white"
							href={`/watch?url=${encodeURIComponent(stream.url)}`}
							target="_blank"
							rel="noopener noreferrer"
						>
							watch
						</a>
					{/each}
				</ul>
			</div>
			<hr />
		{/each}
	</div>
</main>

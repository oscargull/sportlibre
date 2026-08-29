<script lang="ts">
	import Hls from 'hls.js';
	import { page } from '$app/state';

	interface ResolveResponse {
		status: string;
		data: { url: string };
	}

	let status = $state('resolving stream...');
	let streamURL = $state('');
	let videoElement = $state<HTMLVideoElement | null>(null);
	let hlsInstance: Hls | null = null;
	let playerURL = $derived(new URL(page.url.searchParams.get('url') ?? '', location.origin));
	let canResolve = $derived(playerURL.protocol === 'https:' && playerURL.hostname !== '');

	$effect(() => {
		if (!canResolve) {
			status = 'error: a valid https stream URL is required';
			return;
		}

		resolveStream(playerURL.toString());
	});

	async function resolveStream(playerPageURL: string) {
		status = 'resolving stream...';
		try {
			const response = await fetch('http://localhost:8080/api/resolve/', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ url: playerPageURL })
			});
			if (!response.ok) {
				const body = await response.json();
				throw new Error(body.data || `HTTP error ${response.status}`);
			}
			const body: ResolveResponse = await response.json();
			streamURL = body.data.url;
			status = 'loading stream...';
		} catch (error) {
			console.error(error);
			status = `error: ${(error as Error).message}`;
		}
	}

	$effect(() => {
		if (!streamURL || !videoElement) return;
		const video = videoElement;

		if (video.canPlayType('application/vnd.apple.mpegurl')) {
			video.src = streamURL;
			void video.play().catch(() => {});
			status = 'watching stream';
			return;
		}

		if (!Hls.isSupported()) {
			status = 'error: HLS playback is not supported';
			return;
		}

		hlsInstance?.destroy();
		hlsInstance = new Hls();
		hlsInstance.on(Hls.Events.ERROR, (_event, data) => {
			if (data.fatal) status = `error: HLS ${data.details}`;
		});
		hlsInstance.on(Hls.Events.MANIFEST_PARSED, () => {
			status = 'watching stream';
			void video.play().catch(() => {});
		});
		hlsInstance.loadSource(streamURL);
		hlsInstance.attachMedia(video);

		return () => {
			hlsInstance?.destroy();
			hlsInstance = null;
		};
	});
</script>

<main>
	<h1>Watching Stream</h1>
	<p>{status}</p>
	{#if streamURL}
		<video bind:this={videoElement} controls playsinline></video>
	{/if}
</main>

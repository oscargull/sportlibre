<script lang="ts">
	import Hls from 'hls.js';

	let {
		src,
		onstatus
	}: {
		src: string;
		onstatus?: (status: string) => void;
	} = $props();

	let videoElement = $state<HTMLVideoElement | null>(null);
	let hlsInstance: Hls | null = null;

	$effect(() => {
		if (!src || !videoElement) return;
		const video = videoElement;

		onstatus?.('loading stream...');

		if (Hls.isSupported()) {
			hlsInstance?.destroy();
			hlsInstance = new Hls();
			hlsInstance.on(Hls.Events.ERROR, (_event, data) => {
				if (data.fatal) onstatus?.(`error: ${data.details}`);
			});
			hlsInstance.on(Hls.Events.MANIFEST_PARSED, () => {
				onstatus?.('watching');
				void video.play().catch(() => {});
			});
			hlsInstance.loadSource(src);
			hlsInstance.attachMedia(video);

			return () => {
				hlsInstance?.destroy();
				hlsInstance = null;
			};
		}

		if (video.canPlayType('application/vnd.apple.mpegurl')) {
			video.src = src;
			void video.play().catch(() => {});
			onstatus?.('watching');
			return;
		}

		onstatus?.('error: HLS not supported');
	});
</script>

<video bind:this={videoElement} controls playsinline class="player"></video>

<style>
	.player {
		width: 100%;
		max-height: 80vh;
		background: #000;
		display: block;
	}
</style>

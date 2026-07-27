<script lang="ts">
	let testMessage = $state('waiting for backend...');

	async function getTestString() {
		try {
			const response = await fetch('http://localhost:8080/api/events/');
			if (!response.ok) {
				throw new Error(`HTTP error ${response.status}`);
			}

			testMessage = await response.json();
		} catch (error) {
			testMessage = 'error connecting to backend';
			console.error(error);
		}
	}
</script>

<main>
	<button class="bg-blue-600 text-white" onclick={getTestString}> test </button>
	<p>{testMessage}</p>
</main>

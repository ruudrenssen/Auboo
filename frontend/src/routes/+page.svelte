<script lang="ts">
	import { getHealth } from '#lib/api.ts';

	const health = getHealth();
</script>

<svelte:head>
	<title>Auboo</title>
</svelte:head>

<main>
	<h1>Auboo</h1>
	{#await health}
		<p>Connecting to the service…</p>
	{:then h}
		<p>Service is up (version {h.version}). The Library comes next.</p>
	{:catch err}
		<p class="error">Can't reach the service: {err.message}</p>
	{/await}
</main>

<style>
	main {
		max-width: 40rem;
		margin: 0 auto;
		padding: 1.5rem 1rem;
		font-family: system-ui, sans-serif;
	}
	.error {
		color: #b00020;
	}
</style>

<script lang="ts">
	import '../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import PlayerBar from '#lib/components/PlayerBar.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<meta name="theme-color" content="#b4532a" />
	<title>Auboo</title>
</svelte:head>

<header>
	<a class="brand" href="/">Auboo</a>
</header>

<main>
	{@render children()}
</main>

<PlayerBar />

<style>
	header {
		max-width: 70rem;
		margin: 0 auto;
		padding: 1rem 1rem 0;
	}
	.brand {
		font-weight: 800;
		font-size: 1.25rem;
		letter-spacing: -0.02em;
		text-decoration: none;
		color: var(--accent);
	}
	main {
		max-width: 70rem;
		margin: 0 auto;
		padding: 0.5rem 1rem 2rem;
	}
</style>

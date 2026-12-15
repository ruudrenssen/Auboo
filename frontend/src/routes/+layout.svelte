<script lang="ts">
	import '../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import PlayerBar from '#lib/components/PlayerBar.svelte';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<meta name="theme-color" content="#b4532a" />
	<title>Auboo</title>
</svelte:head>

<header>
	<a class="brand" href="/">Auboo</a>
	{#if data.me}
		<nav aria-label="Account">
			{#if data.me.playlistImport}<a href="/import">Import</a>{/if}
			<a href="/players">Players</a>
			{#if data.me.admin}
				<a href="/libraries">Libraries</a>
				<a href="/listeners">Listeners</a>
			{/if}
			<a href="/account" class="me" title="Your account">{data.me.name}</a>
		</nav>
	{/if}
</header>

<main>
	{@render children()}
</main>

<!-- The player only exists for a signed-in Listener: its Streams need a Session. -->
{#if data.me}
	<PlayerBar />
{/if}

<style>
	header {
		max-width: 70rem;
		margin: 0 auto;
		padding: 1rem 1rem 0;
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.5rem 1rem;
	}
	.brand {
		font-weight: 800;
		font-size: 1.25rem;
		letter-spacing: -0.02em;
		text-decoration: none;
		color: var(--accent);
	}
	nav {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 0.5rem 1rem;
		align-items: center;
	}
	/* An Admin who imports has five links: keep them on a phone's screen. */
	@media (max-width: 30rem) {
		nav {
			gap: 0.5rem 0.75rem;
		}
	}
	nav a {
		text-decoration: none;
		color: var(--muted);
	}
	nav a:hover {
		color: var(--text);
	}
	.me {
		padding: 0.3rem 0.8rem;
		border: 1px solid var(--line);
		border-radius: 999px;
		color: var(--text) !important;
	}
	main {
		max-width: 70rem;
		margin: 0 auto;
		padding: 0.5rem 1rem 2rem;
	}
</style>

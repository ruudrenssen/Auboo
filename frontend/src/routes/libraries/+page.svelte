<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { addLibrary, removeLibrary, type Library } from '#lib/api.ts';
	import { POLL_MS } from '#lib/scanwatch.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let addError = $state<string | null>(null);
	let busy = $state(false);
	let rowMessage = $state<{ id: string; text: string } | null>(null);

	// While a Library is being scanned for the first time, refresh its count.
	$effect(() => {
		if (!data.libraries.some((l) => l.scanning || l.lastScanAt === null)) return;
		const timer = setTimeout(() => invalidate('app:libraries'), POLL_MS);
		return () => clearTimeout(timer);
	});

	// Adds a new Library, or adds a removed one back: both by folder name.
	async function add(wanted: string, fromForm = false) {
		busy = true;
		addError = null;
		try {
			await addLibrary(wanted.trim());
			if (fromForm) name = '';
			await invalidate('app:libraries');
		} catch (err) {
			addError = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	async function remove(l: Library) {
		const books = l.audiobookCount === 1 ? '1 Audiobook' : `${l.audiobookCount} Audiobooks`;
		if (!confirm(`Remove ${l.name} (${books}) from Auboo? Its folder and books stay on disk, and you can add it back below.`))
			return;
		rowMessage = null;
		try {
			await removeLibrary(l.id);
			await invalidate('app:libraries');
		} catch (err) {
			rowMessage = { id: l.id, text: (err as Error).message };
		}
	}

	function count(l: Library) {
		if (l.scanning || l.lastScanAt === null) return 'Scanning…';
		return l.audiobookCount === 1 ? '1 Audiobook' : `${l.audiobookCount} Audiobooks`;
	}
</script>

<svelte:head><title>Libraries · Auboo</title></svelte:head>

<h1>Libraries</h1>
<p class="muted intro">
	Each Library is a folder in your audiobook folder. Listeners only see the Libraries you give them on
	the <a href="/listeners">Listeners</a> page.
</p>

<ul class="libraries">
	{#each data.libraries as l (l.id)}
		<li class="card">
			<div class="row">
				<div>
					<strong>{l.name}</strong>
					<div class="muted">{count(l)}</div>
				</div>
				<button class="button" onclick={() => remove(l)} disabled={l.scanning}>Remove</button>
			</div>
			{#if rowMessage?.id === l.id}
				<p class="error" role="alert">{rowMessage.text}</p>
			{/if}
		</li>
	{:else}
		<li class="muted">There are no Libraries yet.</li>
	{/each}
</ul>

<form class="card add" onsubmit={(e) => {
		e.preventDefault();
		add(name, true);
	}}>
	<h2>Add a Library</h2>
	<p class="muted">Auboo makes a folder with this name. Put Audiobooks in it, or import playlists into it.</p>
	<label class="field">
		Name
		<input bind:value={name} autocomplete="off" maxlength="100" required />
	</label>
	{#if addError}<p class="error" role="alert">{addError}</p>{/if}
	<button class="button primary" disabled={busy}>Add Library</button>
</form>

{#if data.unlisted.length > 0}
	<section class="card add">
		<h2>Removed Libraries</h2>
		<p class="muted">Their folders and books are still on disk. Add one back to list it again.</p>
		<ul class="removed">
			{#each data.unlisted as l (l.id)}
				<li class="row">
					<span>{l.name}</span>
					<button class="button" disabled={busy} onclick={() => add(l.name)}>Add back</button>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.intro {
		max-width: 40rem;
	}
	.libraries {
		list-style: none;
		padding: 0;
		margin: 0 0 1.5rem;
		max-width: 40rem;
	}
	.libraries .card {
		margin-bottom: 0.75rem;
		padding: 1rem;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		flex-wrap: wrap;
	}
	.add {
		max-width: 40rem;
		margin-bottom: 1.5rem;
	}
	.removed {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	.removed li {
		padding: 0.5rem 0;
		border-top: 1px solid var(--line);
	}
	.error {
		margin: 0.5rem 0 0;
	}
</style>

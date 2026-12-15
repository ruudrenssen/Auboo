<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { importActive, looksLikePlaylist, startImport, type PlaylistImport } from '#lib/api.ts';
	import { percent, totalProgress } from '#lib/imports.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	/** How often to ask how running Imports are doing, in milliseconds. */
	const POLL_MS = 3000;

	let url = $state('');
	let libraryId = $state('');
	let busy = $state(false);
	let formError = $state<string | null>(null);

	// Default to the only Library, or keep the one picked last time.
	$effect(() => {
		if (!libraryId && data.libraries.length > 0) {
			const last = localStorage.getItem('auboo.import.library');
			libraryId = data.libraries.some((l) => l.id === last) ? last! : data.libraries[0].id;
		}
	});

	// While an Import runs, refresh the list now and then.
	const running = $derived(data.imports.some(importActive));
	$effect(() => {
		if (!running) return;
		const t = setInterval(() => invalidate('app:imports'), POLL_MS);
		return () => clearInterval(t);
	});

	const total = $derived(totalProgress(data.imports));

	const urlOk = $derived(url.trim() === '' || looksLikePlaylist(url));

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		formError = null;
		if (!looksLikePlaylist(url)) {
			formError = 'Paste the link of a YouTube playlist: it has list= in it.';
			return;
		}
		busy = true;
		try {
			await startImport(url.trim(), libraryId);
			localStorage.setItem('auboo.import.library', libraryId);
			url = '';
			await invalidate('app:imports');
		} catch (err) {
			formError = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	function statusText(i: PlaylistImport) {
		switch (i.status) {
			case 'starting':
				return 'Reading the playlist…';
			case 'downloading':
				return `Downloading: ${i.done + i.failed} of ${i.total} Tracks · ${percent(i.progress)}`;
			case 'done':
				return i.failed > 0 ? `Done: ${i.done} of ${i.done + i.failed} Tracks` : `Done: ${i.done} Tracks`;
			case 'failed':
				return 'Failed';
		}
	}

	const when = (iso: string) =>
		new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

<svelte:head><title>Import · Auboo</title></svelte:head>

<h1>Import a playlist</h1>

<form class="card start" onsubmit={submit}>
	<p class="muted">
		Paste the link of a YouTube playlist. Each video becomes one Track of a new Audiobook, in
		playlist order.
	</p>
	<label class="field">
		Playlist link
		<input
			type="url"
			bind:value={url}
			placeholder="https://www.youtube.com/playlist?list=…"
			autocomplete="off"
			aria-invalid={!urlOk}
			required
		/>
	</label>
	{#if !urlOk}
		<p class="error hint">That isn't a playlist link yet: it needs list= in it.</p>
	{/if}
	{#if data.libraries.length === 0}
		<p class="error">You don't see any Library yet, so there is nowhere to import into. Ask the Admin.</p>
	{:else}
		<label class="field">
			Into Library
			<select bind:value={libraryId}>
				{#each data.libraries as lib (lib.id)}
					<option value={lib.id}>{lib.name}</option>
				{/each}
			</select>
		</label>
	{/if}
	{#if formError}<p class="error" role="alert">{formError}</p>{/if}
	<button class="button primary" disabled={busy || data.libraries.length === 0}>
		{busy ? 'Starting…' : 'Import'}
	</button>
</form>

<h2>{data.me?.admin ? 'Imports' : 'Your imports'}</h2>
{#if total}
	<section class="card total" aria-label="Total progress">
		<div class="row">
			<strong>
				{total.running === 1 ? '1 playlist importing' : `${total.running} playlists importing`}
			</strong>
			<strong class="pct">{percent(total.progress)}</strong>
		</div>
		<progress max="1" value={total.tracks > 0 ? total.progress : undefined}
			>{percent(total.progress)}</progress
		>
		<p class="muted">
			{total.tracks > 0 ? `${total.finished} of ${total.tracks} Tracks` : 'Reading the playlist…'}
		</p>
	</section>
{/if}
{#if data.imports.length === 0}
	<p class="muted">Nothing imported yet.</p>
{:else}
	<ul class="imports" aria-live="polite">
		{#each data.imports as i (i.id)}
			<li class="card">
				<div class="row">
					<div class="what">
						<strong>{i.title || 'YouTube playlist'}</strong>
						<div class="muted">
							into {i.libraryName || 'a Library that is gone'}
							{#if data.me?.admin}· by {i.listenerName}{/if}
							· {when(i.createdAt)}
						</div>
					</div>
					{#if i.status === 'done' && i.audiobookId}
						<a class="button primary" href="/book/{i.audiobookId}">Listen</a>
					{/if}
				</div>
				<p class="status {i.status}">{statusText(i)}</p>
				{#if importActive(i)}
					<progress max="1" value={i.status === 'starting' ? undefined : i.progress}
						>{Math.round(i.progress * 100)}%</progress
					>
				{/if}
				{#if i.error}<p class={i.status === 'failed' ? 'error' : 'muted'}>{i.error}</p>{/if}
				{#if i.status === 'done' && !i.audiobookId}
					<p class="muted">The Audiobook isn't in the Library yet. It shows up after the next Scan.</p>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

<style>
	.start,
	.total,
	.imports {
		max-width: 40rem;
	}
	.start {
		margin-bottom: 2rem;
	}
	.start p:first-child {
		margin-top: 0;
	}
	.hint {
		margin: -0.6rem 0 1rem;
		font-size: 0.9rem;
	}
	select {
		padding: 0.6rem 0.8rem;
		border-radius: var(--radius);
		border: 1px solid var(--line);
		background: var(--surface);
		color: inherit;
		font: inherit;
	}
	.imports {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	.imports .card {
		margin-bottom: 0.75rem;
		padding: 1rem;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.what {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.status {
		margin: 0.5rem 0 0.25rem;
	}
	.status.done {
		color: var(--accent);
	}
	.imports p {
		margin-bottom: 0;
	}
	.total {
		margin-bottom: 1rem;
		padding: 1rem;
	}
	.total progress {
		height: 0.9rem;
		margin: 0.6rem 0 0.25rem;
	}
	.total p {
		margin: 0;
	}
	.pct {
		font-variant-numeric: tabular-nums;
	}
	progress {
		width: 100%;
		accent-color: var(--accent);
	}
</style>

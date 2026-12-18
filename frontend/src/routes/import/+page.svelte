<script lang="ts">
	import { invalidate } from '$app/navigation';
	import {
		dismissImport,
		importActive,
		startImport,
		youtubeLink,
		type ImportKind,
		type PlaylistImport
	} from '#lib/api.ts';
	import { percent, totalProgress } from '#lib/imports.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	/** How often to ask how running Imports are doing, in milliseconds. */
	const POLL_MS = 3000;

	let url = $state('');
	/** What to import from a link that names a video and its playlist; the Listener picks it. */
	let chosen = $state<ImportKind | null>(null);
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

	const link = $derived(youtubeLink(url));
	const urlOk = $derived(url.trim() === '' || link !== null);
	/** The link names a video inside a playlist, so the Listener has to choose. */
	const ask = $derived(link?.video === true && link.playlist);
	const kind = $derived<ImportKind | null>(
		link === null ? null : ask ? chosen : link.video ? 'video' : 'playlist'
	);
	// A new link asks afresh.
	$effect(() => {
		void url;
		chosen = null;
	});

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		formError = null;
		if (link === null) {
			formError = 'Paste the link of a YouTube video or playlist.';
			return;
		}
		if (kind === null) {
			formError = 'Choose: only this video, or the whole playlist.';
			return;
		}
		busy = true;
		try {
			await startImport(url.trim(), libraryId, kind);
			localStorage.setItem('auboo.import.library', libraryId);
			url = '';
			await invalidate('app:imports');
		} catch (err) {
			formError = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	/** Imports clicked away, hidden at once while the list reloads. */
	let gone = $state<string[]>([]);
	const shown = $derived(data.imports.filter((i) => !gone.includes(i.id)));

	async function dismiss(i: PlaylistImport) {
		gone = [...gone, i.id];
		try {
			await dismissImport(i.id);
		} catch (err) {
			gone = gone.filter((id) => id !== i.id);
			formError = (err as Error).message;
			return;
		}
		await invalidate('app:imports');
	}

	function statusText(i: PlaylistImport) {
		switch (i.status) {
			case 'starting':
				return i.kind === 'video' ? 'Reading the video…' : 'Reading the playlist…';
			case 'downloading':
				return `Downloading: ${i.done + i.failed} of ${i.total} Tracks · ${percent(i.progress)}`;
			case 'done':
				return i.failed > 0 ? `Done: ${i.done} of ${i.done + i.failed} Tracks` : i.done === 1 ? 'Done: 1 Track' : `Done: ${i.done} Tracks`;
			case 'failed':
				return 'Failed';
		}
	}

	const when = (iso: string) =>
		new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

<svelte:head><title>Import · Auboo</title></svelte:head>

<h1>Import from YouTube</h1>

<form class="card start" onsubmit={submit}>
	<p class="muted">
		Paste the link of a YouTube video or playlist. A video becomes an Audiobook with one Track; a
		playlist becomes an Audiobook with one Track per video, in playlist order. YouTube chapters
		become Chapters.
	</p>
	<label class="field">
		YouTube link
		<input
			type="url"
			bind:value={url}
			placeholder="https://www.youtube.com/watch?v=…"
			autocomplete="off"
			aria-invalid={!urlOk}
			required
		/>
	</label>
	{#if !urlOk}
		<p class="error hint">That isn't a YouTube video or playlist link yet.</p>
	{/if}
	{#if ask}
		<div class="choice" role="group" aria-labelledby="choice-label">
			<p id="choice-label">This video is part of a playlist.</p>
			<div class="buttons">
				<button
					type="button"
					class="button"
					class:primary={chosen === 'video'}
					aria-pressed={chosen === 'video'}
					onclick={() => (chosen = 'video')}>Only this video</button
				>
				<button
					type="button"
					class="button"
					class:primary={chosen === 'playlist'}
					aria-pressed={chosen === 'playlist'}
					onclick={() => (chosen = 'playlist')}>Whole playlist</button
				>
			</div>
		</div>
	{/if}
	{#if data.libraries.length === 0}
		<p class="error">Ask the administrator to add libraries before you can listen to or import audiobooks.</p>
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
	<button class="button primary" disabled={busy || data.libraries.length === 0 || (ask && !chosen)}>
		{busy ? 'Starting…' : 'Import'}
	</button>
</form>

<h2>{data.me?.admin ? 'Imports' : 'Your imports'}</h2>
{#if total}
	<section class="card total" aria-label="Total progress">
		<div class="row">
			<strong>
				{total.running === 1 ? '1 import running' : `${total.running} imports running`}
			</strong>
			<strong class="pct">{percent(total.progress)}</strong>
		</div>
		<progress max="1" value={total.tracks > 0 ? total.progress : undefined}
			>{percent(total.progress)}</progress
		>
		<p class="muted">
			{total.tracks > 0 ? `${total.finished} of ${total.tracks} Tracks` : 'Reading the link…'}
		</p>
	</section>
{/if}
{#if shown.length === 0}
	<p class="muted">{data.imports.length === 0 && gone.length === 0 ? 'Nothing imported yet.' : 'No recent imports.'}</p>
{:else}
	<ul class="imports" aria-live="polite">
		{#each shown as i (i.id)}
			<li class="card">
				<div class="row">
					<div class="what">
						<strong>{i.title || (i.kind === 'video' ? 'YouTube video' : 'YouTube playlist')}</strong>
						<div class="muted">
							into {i.libraryName || 'a Library that is gone'}
							{#if data.me?.admin}· by {i.listenerName}{/if}
							· {when(i.createdAt)}
						</div>
					</div>
					{#if i.status === 'done' && i.audiobookId}
						<a class="button primary" href="/book/{i.audiobookId}">Listen</a>
					{/if}
					{#if !importActive(i)}
						<button
							class="dismiss"
							onclick={() => dismiss(i)}
							aria-label="Remove from this list"
							title="Remove from this list">✕</button
						>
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
	.choice {
		margin-bottom: 1rem;
	}
	.choice p {
		margin: 0 0 0.5rem;
	}
	.choice .buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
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
		flex: 1;
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.dismiss {
		flex: none;
		width: 2.25rem;
		height: 2.25rem;
		border: none;
		border-radius: 50%;
		background: none;
		color: var(--muted);
		font: inherit;
		font-size: 1rem;
		cursor: pointer;
	}
	.dismiss:hover,
	.dismiss:focus-visible {
		background: var(--line);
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

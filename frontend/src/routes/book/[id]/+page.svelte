<script lang="ts">
	import { downloadUrl, trackDownloadUrl } from '#lib/api.ts';
	import { bytes, clock, length, people } from '#lib/format.ts';
	import { player, savedPosition } from '#lib/player.svelte.ts';
	import { chapterAt, chapterStart, toBookTime } from '#lib/timeline.ts';
	import Cover from '#lib/components/Cover.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const book = $derived(data.book);

	const isCurrent = $derived(player.book?.id === book.id);
	const saved = $derived(savedPosition(book.id));
	const resumeAt = $derived(saved ? toBookTime(book, saved) : 0);
	const currentChapter = $derived(
		isCurrent ? player.chapter?.index : saved ? chapterAt(book, saved) : undefined
	);

	function playFromChapter(index: number) {
		if (!isCurrent) player.open(book, false);
		player.playChapter(index);
	}

	function mainAction() {
		if (isCurrent) player.toggle();
		else player.open(book, true);
	}

	function restart() {
		player.open(book, true, { track: 0, position: 0 });
	}
</script>

<svelte:head><title>{book.title} · Auboo</title></svelte:head>

<a class="back" href="/library/{book.libraryId}">← Library</a>

<article>
	<div class="cover"><Cover id={book.id} title={book.title} hasCover={book.hasCover} size={600} /></div>

	<div class="info">
		<h1>{book.title}</h1>
		{#if book.authors.length}
			<p class="by">
				{#each book.authors as a, i (a)}{i ? ', ' : ''}<a href="/library/{book.libraryId}?q={encodeURIComponent(a)}">{a}</a>{/each}
			</p>
		{/if}
		{#if book.narrators.length}<p class="muted">Read by {people(book.narrators)}</p>{/if}
		{#if book.series}
			<p>
				<a href="/library/{book.libraryId}?series={book.series.id}">{book.series.name}</a>
				{#if book.series.position !== null}<span class="muted"> · book {book.series.position}</span>{/if}
			</p>
		{/if}
		<p class="muted">
			{length(book.durationSeconds)}{book.year ? ` · ${book.year}` : ''} · {book.chapters.length}
			{book.chapters.length === 1 ? 'Chapter' : 'Chapters'}
		</p>

		<div class="actions">
			<button class="button primary" onclick={mainAction}>
				{#if isCurrent && player.playing}❚❚ Pause
				{:else if isCurrent || resumeAt > 5}▶ Resume at {clock(isCurrent ? player.bookTime : resumeAt)}
				{:else}▶ Play{/if}
			</button>
			{#if isCurrent || resumeAt > 5}
				<button class="button" onclick={restart}>Start over</button>
			{/if}
			<a class="button" href={downloadUrl(book.id)} download>
				⤓ Download <span class="muted">{bytes(book.sizeBytes)}</span>
			</a>
		</div>

		{#if book.description}<p class="description">{book.description}</p>{/if}
	</div>
</article>

<section>
	<h2>Chapters</h2>
	<ol class="chapters">
		{#each book.chapters as ch (ch.index)}
			<li>
				<button onclick={() => playFromChapter(ch.index)} aria-current={ch.index === currentChapter ? 'true' : undefined}>
					<span class="title">{ch.title}</span>
					<span class="muted">{clock(chapterStart(book, ch))}</span>
				</button>
			</li>
		{/each}
	</ol>
</section>

{#if book.tracks.length > 1}
	<details>
		<summary>Files ({book.tracks.length})</summary>
		<ul class="files">
			{#each book.tracks as t (t.index)}
				<li>
					<span>{t.discFolder ? `${t.discFolder} / ` : ''}{t.fileName}</span>
					<a href={trackDownloadUrl(book.id, t.index)} download>{bytes(t.sizeBytes)} ⤓</a>
				</li>
			{/each}
		</ul>
	</details>
{/if}

<style>
	.back {
		display: inline-block;
		margin: 0.25rem 0 1rem;
		color: var(--muted);
		text-decoration: none;
	}
	article {
		display: grid;
		grid-template-columns: minmax(10rem, 18rem) 1fr;
		gap: 2rem;
		align-items: start;
	}
	@media (max-width: 40rem) {
		article {
			grid-template-columns: 1fr;
			gap: 1rem;
		}
		.cover {
			max-width: 16rem;
			margin: 0 auto;
			width: 70%;
		}
	}
	h1 {
		margin: 0 0 0.25rem;
		font-size: clamp(1.5rem, 4vw, 2.25rem);
		line-height: 1.15;
	}
	.info p {
		margin: 0.25rem 0;
	}
	.by {
		font-size: 1.1rem;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin: 1rem 0;
	}
	.description {
		white-space: pre-line;
		max-width: 40rem;
	}
	h2 {
		margin-top: 2rem;
		font-size: 1.1rem;
	}
	.chapters {
		list-style: none;
		padding: 0;
		margin: 0;
		border-top: 1px solid var(--line);
	}
	.chapters button {
		display: flex;
		justify-content: space-between;
		gap: 1rem;
		width: 100%;
		padding: 0.7rem 0.25rem;
		border: none;
		border-bottom: 1px solid var(--line);
		background: none;
		text-align: left;
	}
	.chapters button:hover {
		background: var(--surface);
	}
	.chapters button[aria-current] .title {
		color: var(--accent);
		font-weight: 600;
	}
	.chapters .muted {
		font-variant-numeric: tabular-nums;
	}
	details {
		margin-top: 1.5rem;
	}
	.files {
		list-style: none;
		padding: 0;
	}
	.files li {
		display: flex;
		justify-content: space-between;
		gap: 1rem;
		padding: 0.3rem 0;
		font-size: 0.9rem;
		border-bottom: 1px solid var(--line);
	}
	.files span {
		overflow-wrap: anywhere;
	}
	.files a {
		white-space: nowrap;
	}
</style>

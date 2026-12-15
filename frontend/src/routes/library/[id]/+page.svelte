<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { untrack } from 'svelte';
	import { listAudiobooks, listLibraries, startScan, type AudiobookSummary } from '#lib/api.ts';
	import { browsable } from '#lib/libraries.ts';
	import { POLL_MS, scanOver, type ScanState } from '#lib/scanwatch.ts';
	import { length, people } from '#lib/format.ts';
	import { player } from '#lib/player.svelte.ts';
	import Cover from '#lib/components/Cover.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// More pages are appended to what the page load returned.
	let extra = $state<AudiobookSummary[]>([]);
	let cursor = $state<string | null>(null);
	let loadingMore = $state(false);
	let search = $state('');
	let scanRequested = $state(false);

	$effect.pre(() => {
		extra = [];
		cursor = data.page.nextCursor;
		search = data.q;
	});

	const tabs = $derived(browsable(data.libraries, data.library.id));
	const books = $derived([...data.page.audiobooks, ...extra]);
	const activeSeries = $derived(data.series.find((s) => s.id === data.seriesId));

	function setQuery(q: string, series = data.seriesId) {
		const params = new URLSearchParams();
		if (q) params.set('q', q);
		if (series) params.set('series', series);
		goto(`?${params}`, { reset: false, replace: true });
	}

	let timer: ReturnType<typeof setTimeout>;
	function onSearch() {
		clearTimeout(timer);
		timer = setTimeout(() => setQuery(search.trim()), 250);
	}

	async function loadMore() {
		if (!cursor) return;
		loadingMore = true;
		try {
			const next = await listAudiobooks(data.library.id, { q: data.q, seriesId: data.seriesId, cursor, limit: 60 });
			extra = [...extra, ...next.audiobooks];
			cursor = next.nextCursor;
		} finally {
			loadingMore = false;
		}
	}

	// While a Scan runs, poll the Library and reload the page once it is over.
	let watchToken = 0;

	async function watchScan(libraryId: string, before: ScanState) {
		const token = ++watchToken;
		let sawScanning = before.scanning;
		for (let polls = 1; ; polls++) {
			await new Promise((r) => setTimeout(r, POLL_MS));
			if (token !== watchToken) return; // left the page or started another watch
			const libs = await listLibraries().catch(() => null);
			if (token !== watchToken) return;
			if (!libs) continue; // service briefly unreachable: ask again
			const now = libs.find((l) => l.id === libraryId);
			if (!now) break;
			sawScanning ||= now.scanning;
			if (scanOver(before, now, sawScanning, polls)) break;
		}
		await invalidateAll();
	}

	// A Scan already running when the page opens (such as the periodic one) also refreshes it.
	// Polling stops when the page goes away or shows other data.
	$effect(() => {
		const { id, scanning, lastScanAt } = data.library;
		if (!scanning) return;
		untrack(() => watchScan(id, { scanning, lastScanAt }));
		return () => watchToken++;
	});

	async function rescan() {
		scanRequested = true;
		const { id, lastScanAt } = data.library;
		try {
			await startScan(id);
			await watchScan(id, { scanning: false, lastScanAt });
		} finally {
			scanRequested = false;
		}
	}
</script>

<svelte:head><title>{data.library.name} · Auboo</title></svelte:head>

{#if tabs.length > 1}
	<nav class="tabs" aria-label="Libraries">
		{#each tabs as lib (lib.id)}
			<a href="/library/{lib.id}" aria-current={lib.id === data.library.id ? 'page' : undefined}>{lib.name}</a>
		{/each}
	</nav>
{/if}

<div class="toolbar">
	<label class="search">
		<span class="visually-hidden">Search</span>
		<input
			type="search"
			placeholder="Search"
			title="Search titles, Authors, narrators and Series"
			bind:value={search}
			oninput={onSearch}
		/>
	</label>
	{#if data.me?.admin}
		<button class="button" onclick={rescan} disabled={scanRequested || data.library.scanning}>
			{scanRequested || data.library.scanning ? 'Scanning…' : 'Rescan'}
		</button>
	{/if}
</div>

{#if data.continuing.length > 0}
	<section class="continue" aria-labelledby="continue-heading">
		<h2 id="continue-heading">Continue listening</h2>
		<ul>
			{#each data.continuing as c (c.audiobook.id)}
				{@const b = c.audiobook}
				{@const at = player.book?.id === b.id ? player.bookTime : c.bookSeconds}
				<li>
					<a href="/book/{b.id}">
						<Cover id={b.id} title={b.title} hasCover={b.hasCover} size={160} />
						<span class="bar" aria-hidden="true"><span style:width="{(100 * at) / b.durationSeconds}%"></span></span>
						<strong>{b.title}</strong>
						<span class="muted small">{b.durationSeconds - at < 60 ? 'under 1 min' : length(b.durationSeconds - at)} left</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>
{/if}

{#if data.series.length > 0}
	<nav class="chips" aria-label="Series">
		{#if activeSeries}
			<button class="chip active" onclick={() => setQuery(data.q, '')}>✕ {activeSeries.name}</button>
		{:else}
			{#each data.series as s (s.id)}
				<button class="chip" onclick={() => setQuery(data.q, s.id)}>{s.name} <span class="muted">{s.audiobookCount}</span></button>
			{/each}
		{/if}
	</nav>
{/if}

{#if books.length === 0}
	<p class="muted empty">
		{#if data.q || data.seriesId}No Audiobooks match.
		{:else if data.library.scanning}Scanning this Library…
		{:else}This Library is empty.{/if}
	</p>
{:else}
	<ul class="grid">
		{#each books as b (b.id)}
			<li>
				<a href="/book/{b.id}">
					<Cover id={b.id} title={b.title} hasCover={b.hasCover} />
					<strong>{b.title}</strong>
					<span class="muted">{people(b.authors)}</span>
					<span class="muted small">
						{[b.series && `${b.series.name}${b.series.position !== null ? ` #${b.series.position}` : ''}`, length(b.durationSeconds)]
							.filter(Boolean)
							.join(' · ')}
					</span>
				</a>
			</li>
		{/each}
	</ul>
	{#if cursor}
		<p class="more"><button class="button" onclick={loadMore} disabled={loadingMore}>{loadingMore ? 'Loading…' : 'Show more'}</button></p>
	{/if}
{/if}

<style>
	.tabs {
		display: flex;
		gap: 0.25rem;
		overflow-x: auto;
		margin-bottom: 0.75rem;
	}
	.tabs a {
		padding: 0.4rem 0.9rem;
		border-radius: 999px;
		text-decoration: none;
		color: var(--muted);
		white-space: nowrap;
	}
	.tabs a[aria-current='page'] {
		background: var(--text);
		color: var(--bg);
	}
	.toolbar {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
	}
	.search {
		flex: 1;
	}
	.search input {
		width: 100%;
		padding: 0.6rem 1rem;
		border-radius: 999px;
		border: 1px solid var(--line);
		background: var(--surface);
	}
	.chips {
		display: flex;
		gap: 0.4rem;
		overflow-x: auto;
		padding-bottom: 0.5rem;
		margin-bottom: 0.5rem;
		scrollbar-width: thin;
	}
	.chip {
		flex: none;
		border: 1px solid var(--line);
		background: var(--surface);
		border-radius: 999px;
		padding: 0.3rem 0.8rem;
		font-size: 0.9rem;
	}
	.chip.active {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--accent-text);
	}
	.grid {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(9.5rem, 1fr));
		gap: 1.25rem 1rem;
	}
	.grid a {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		text-decoration: none;
	}
	.grid strong {
		margin-top: 0.4rem;
		line-height: 1.25;
	}
	.grid span {
		font-size: 0.9rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.small {
		font-size: 0.8rem !important;
	}
	@media (max-width: 30rem) {
		.grid {
			grid-template-columns: repeat(2, 1fr);
		}
	}
	.continue h2 {
		font-size: 1.05rem;
		margin: 0.5rem 0 0.6rem;
	}
	.continue ul {
		list-style: none;
		padding: 0 0 0.5rem;
		margin: 0 0 1rem;
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: 7.5rem;
		gap: 0.9rem;
		overflow-x: auto;
		scroll-snap-type: x proximity;
	}
	.continue li {
		scroll-snap-align: start;
	}
	.continue a {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		text-decoration: none;
	}
	.continue strong {
		font-size: 0.9rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.bar {
		display: block;
		height: 3px;
		border-radius: 2px;
		background: var(--line);
		margin-top: 0.35rem;
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--accent);
	}
	.more,
	.empty {
		text-align: center;
		margin: 2rem 0;
	}
</style>

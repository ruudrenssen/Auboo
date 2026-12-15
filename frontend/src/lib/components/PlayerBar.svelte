<script lang="ts">
	import { onMount } from 'svelte';
	import { player } from '#lib/player.svelte.ts';
	import { clock } from '#lib/format.ts';
	import Cover from './Cover.svelte';

	let audio: HTMLAudioElement;
	let bar = $state<HTMLElement>();
	let scrubbing = $state<number | null>(null);

	const rates = [0.8, 1, 1.2, 1.5, 1.75, 2];

	onMount(() => player.attach(audio));

	// Keep page content clear of the bar.
	$effect(() => {
		if (!bar) {
			document.documentElement.style.setProperty('--player-height', '0px');
			return;
		}
		const ro = new ResizeObserver(() =>
			document.documentElement.style.setProperty('--player-height', `${bar!.offsetHeight}px`)
		);
		ro.observe(bar);
		return () => ro.disconnect();
	});

	function nextRate() {
		const i = rates.indexOf(player.rate);
		player.setRate(rates[(i + 1) % rates.length]);
	}

	const shown = $derived(scrubbing ?? player.bookTime);
</script>

<audio bind:this={audio} preload="metadata"></audio>

{#if player.book}
	{@const book = player.book}
	<section class="bar" bind:this={bar} aria-label="Player">
		<div class="progress">
			<span class="time">{clock(shown)}</span>
			<input
				type="range"
				min="0"
				max={player.duration}
				step="1"
				value={shown}
				aria-label="Position in the Audiobook"
				oninput={(e) => (scrubbing = Number(e.currentTarget.value))}
				onchange={(e) => {
					player.seek(Number(e.currentTarget.value));
					scrubbing = null;
				}}
			/>
			<span class="time">-{clock(player.duration - shown)}</span>
		</div>

		<div class="row">
			<a class="now" href="/book/{book.id}">
				<div class="thumb"><Cover id={book.id} title={book.title} hasCover={book.hasCover} size={96} /></div>
				<div class="text">
					<strong>{book.title}</strong>
					<span class="muted">
						{#if player.error}<span class="error">{player.error}</span>
						{:else if player.chapter}{player.chapter.title}
						{:else}{book.authors.join(', ')}{/if}
					</span>
				</div>
			</a>

			<div class="controls">
				<button class="icon" onclick={() => player.previousChapter()} aria-label="Previous Chapter" title="Previous Chapter">⏮</button>
				<button class="icon" onclick={() => player.skip(-15)} aria-label="Back 15 seconds" title="Back 15 seconds">↺<small>15</small></button>
				<button class="play" onclick={() => player.toggle()} aria-label={player.playing ? 'Pause' : 'Play'}>
					{#if player.loading && player.playing}…{:else if player.playing}❚❚{:else}▶{/if}
				</button>
				<button class="icon" onclick={() => player.skip(30)} aria-label="Forward 30 seconds" title="Forward 30 seconds">↻<small>30</small></button>
				<button class="icon" onclick={() => player.nextChapter()} aria-label="Next Chapter" title="Next Chapter">⏭</button>
				<button class="rate" onclick={nextRate} aria-label="Playback speed {player.rate}×" title="Playback speed">{player.rate}×</button>
			</div>
		</div>
	</section>
{/if}

<style>
	.bar {
		position: fixed;
		inset: auto 0 0 0;
		z-index: 10;
		background: var(--surface);
		border-top: 1px solid var(--line);
		box-shadow: 0 -4px 20px rgb(0 0 0 / 0.08);
		padding: 0.4rem 1rem calc(0.6rem + env(safe-area-inset-bottom));
	}
	.progress {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		max-width: 70rem;
		margin: 0 auto;
	}
	.progress input {
		flex: 1;
		accent-color: var(--accent);
	}
	.time {
		font-variant-numeric: tabular-nums;
		font-size: 0.8rem;
		color: var(--muted);
		min-width: 3.6rem;
	}
	.time:last-child {
		text-align: right;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 1rem;
		max-width: 70rem;
		margin: 0 auto;
	}
	.now {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex: 1;
		min-width: 0;
		text-decoration: none;
	}
	.thumb {
		width: 3rem;
		flex: none;
	}
	.text {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.text > * {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.controls {
		display: flex;
		align-items: center;
		gap: 0.25rem;
	}
	button {
		border: none;
		background: none;
		border-radius: 999px;
		min-width: 2.75rem;
		height: 2.75rem;
		font-size: 1.15rem;
	}
	button:hover {
		background: var(--line);
	}
	button small {
		font-size: 0.6rem;
	}
	.play {
		background: var(--accent);
		color: var(--accent-text);
		width: 3.25rem;
		height: 3.25rem;
	}
	.play:hover {
		background: var(--accent);
		filter: brightness(1.1);
	}
	.rate {
		font-size: 0.85rem;
		font-variant-numeric: tabular-nums;
	}

	/* Phones: title above, controls centred below. */
	@media (max-width: 40rem) {
		.row {
			flex-direction: column;
			align-items: stretch;
			gap: 0.3rem;
		}
		.controls {
			justify-content: space-between;
		}
		.thumb {
			width: 2.5rem;
		}
	}
</style>

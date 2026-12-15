<script lang="ts">
	// The playhead. Drag it to scrub: close to the bar each step is 3 s,
	// farther away (up or down) the steps grow (docs/ROADMAP.md). Nothing
	// seeks until release. A tap seeks straight to that spot.
	import type { Audiobook } from '#lib/api.ts';
	import { clock, length } from '#lib/format.ts';
	import { TAP_SLOP, bandFor, clamp, moveTarget, type Band } from '#lib/scrub.ts';
	import { chapterAt, chapterStart, fromBookTime } from '#lib/timeline.ts';

	let {
		book,
		value,
		duration,
		onseek,
		onchapter,
		preview = $bindable(null)
	}: {
		book: Audiobook;
		value: number;
		duration: number;
		onseek: (time: number) => void;
		onchapter: (delta: 1 | -1) => void;
		/** The time being scrubbed to, or null when not scrubbing. */
		preview?: number | null;
	} = $props();

	let track: HTMLDivElement;
	let drag = $state<{ id: number; lastX: number; startX: number; moved: boolean; band: Band; dy: number } | null>(null);

	const shown = $derived(preview ?? value);
	const percent = $derived(duration > 0 ? (shown / duration) * 100 : 0);

	function chapterTitleAt(time: number) {
		const i = chapterAt(book, fromBookTime(book, time));
		return i >= 0 ? book.chapters[i].title : '';
	}

	// Chapter marks on the bar, when there are not too many to see.
	const marks = $derived(
		book.chapters.length > 1 && book.chapters.length <= 80 && duration > 0
			? book.chapters.slice(1).map((c) => (chapterStart(book, c) / duration) * 100)
			: []
	);

	function distanceFromBar(e: PointerEvent) {
		const r = track.getBoundingClientRect();
		return e.clientY - (r.top + r.height / 2);
	}

	function onpointerdown(e: PointerEvent) {
		if (e.button !== 0) return;
		track.setPointerCapture(e.pointerId);
		drag = { id: e.pointerId, lastX: e.clientX, startX: e.clientX, moved: false, band: bandFor(0), dy: 0 };
		preview = value;
		e.preventDefault();
	}

	function onpointermove(e: PointerEvent) {
		if (!drag || e.pointerId !== drag.id || preview === null) return;
		if (!drag.moved && Math.abs(e.clientX - drag.startX) < TAP_SLOP && Math.abs(distanceFromBar(e)) < TAP_SLOP * 4) return;
		drag.moved = true;
		drag.dy = distanceFromBar(e);
		const band = bandFor(drag.dy);
		if (band !== drag.band) navigator.vibrate?.(8);
		drag.band = band;
		preview = moveTarget(preview, e.clientX - drag.lastX, band, duration);
		drag.lastX = e.clientX;
	}

	function onpointerup(e: PointerEvent) {
		if (!drag || e.pointerId !== drag.id) return;
		let target = preview ?? value;
		if (!drag.moved) {
			// A tap: seek to that spot on the bar.
			const r = track.getBoundingClientRect();
			target = clamp((e.clientX - r.left) / r.width, 0, 1) * duration;
		}
		drag = null;
		preview = null;
		onseek(Math.round(target));
	}

	function onpointercancel() {
		drag = null;
		preview = null;
	}

	function onkeydown(e: KeyboardEvent) {
		const keys: Record<string, () => void> = {
			ArrowLeft: () => onseek(value - (e.shiftKey ? 60 : 15)),
			ArrowRight: () => onseek(value + (e.shiftKey ? 60 : 15)),
			ArrowDown: () => onseek(value - (e.shiftKey ? 60 : 15)),
			ArrowUp: () => onseek(value + (e.shiftKey ? 60 : 15)),
			PageUp: () => onchapter(-1),
			PageDown: () => onchapter(1),
			Home: () => onseek(0),
			End: () => onseek(duration)
		};
		const action = keys[e.key];
		if (action) {
			e.preventDefault();
			action();
		}
	}

	const valueText = $derived.by(() => {
		const title = chapterTitleAt(shown);
		return `${length(shown)} of ${length(duration)}${title ? `, ${title}` : ''}`;
	});

	// Keep the bubble on screen near the ends of the bar.
	const bubbleLeft = $derived(clamp(percent, 8, 92));
</script>

<div
	class="scrubber"
	class:dragging={drag?.moved}
	bind:this={track}
	role="slider"
	tabindex="0"
	aria-label="Position in the Audiobook. Drag, and move away from the bar for bigger steps."
	aria-valuemin={0}
	aria-valuemax={Math.round(duration)}
	aria-valuenow={Math.round(shown)}
	aria-valuetext={valueText}
	{onpointerdown}
	{onpointermove}
	{onpointerup}
	{onpointercancel}
	{onkeydown}
>
	<div class="rail">
		{#each marks as m, i (i)}<span class="mark" style:left="{m}%"></span>{/each}
		<div class="fill" style:width="{percent}%"></div>
	</div>
	<div class="thumb" style:left="{percent}%"></div>

	{#if drag?.moved && preview !== null}
		<!-- Above the finger, so it stays visible when moving up for bigger steps. -->
		<div class="bubble" style:left="{bubbleLeft}%" style:bottom="calc(100% + {Math.max(8, 56 - drag.dy)}px)" role="status">
			<strong>{clock(preview)}</strong>
			{#if chapterTitleAt(preview)}<span class="chapter">{chapterTitleAt(preview)}</span>{/if}
			<span class="band">{drag.band.label}</span>
		</div>
	{/if}
</div>

<style>
	.scrubber {
		position: relative;
		flex: 1;
		height: 2rem; /* a generous touch target around a thin rail */
		touch-action: none;
		cursor: pointer;
		user-select: none;
		-webkit-user-select: none;
	}
	.rail {
		position: absolute;
		inset: calc(50% - 2px) 0 auto 0;
		height: 4px;
		border-radius: 2px;
		background: var(--line);
	}
	.fill {
		height: 100%;
		border-radius: inherit;
		background: var(--accent);
	}
	.mark {
		position: absolute;
		top: 0;
		width: 2px;
		height: 100%;
		background: var(--bg);
		opacity: 0.7;
	}
	.thumb {
		position: absolute;
		top: 50%;
		width: 14px;
		height: 14px;
		margin: -7px 0 0 -7px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow: 0 0 0 3px var(--surface);
		transition: transform 0.1s;
	}
	.scrubber:hover .thumb,
	.scrubber:focus-visible .thumb,
	.dragging .thumb {
		transform: scale(1.35);
	}
	.bubble {
		position: absolute;
		transform: translateX(-50%);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.05rem;
		min-width: 7rem;
		max-width: 16rem;
		padding: 0.45rem 0.75rem;
		border-radius: var(--radius);
		background: var(--text);
		color: var(--bg);
		box-shadow: 0 6px 20px rgb(0 0 0 / 0.25);
		pointer-events: none;
		text-align: center;
	}
	.bubble strong {
		font-size: 1.2rem;
		font-variant-numeric: tabular-nums;
	}
	.chapter {
		font-size: 0.8rem;
		max-width: 100%;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.band {
		font-size: 0.7rem;
		opacity: 0.75;
	}
</style>

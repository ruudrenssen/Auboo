// Precision scrubbing: the farther the pointer is from the bar, the bigger
// each step (docs/ROADMAP.md).

export type Band = { maxDistance: number; step: number; label: string };

/** Speed bands by distance from the bar, in CSS pixels. */
export const BANDS: Band[] = [
	{ maxDistance: 40, step: 3, label: 'Fine · 3 s' },
	{ maxDistance: 100, step: 15, label: '15 s' },
	{ maxDistance: 180, step: 60, label: '1 min' },
	{ maxDistance: Infinity, step: 300, label: '5 min' }
];

/** Horizontal pixels per step. */
export const PX_PER_STEP = 8;

/** Movement below this many pixels counts as a tap, not a drag. */
export const TAP_SLOP = 5;

export function bandFor(distance: number): Band {
	return BANDS.find((b) => Math.abs(distance) < b.maxDistance) ?? BANDS[BANDS.length - 1];
}

/**
 * Moves a scrub target by a horizontal pointer movement. Steps are relative
 * to where the pointer was, so changing band never makes the target jump.
 */
export function moveTarget(target: number, dx: number, band: Band, duration: number): number {
	return clamp(target + (dx / PX_PER_STEP) * band.step, 0, duration);
}

export function clamp(v: number, min: number, max: number) {
	return Math.min(max, Math.max(min, v));
}

import { describe, expect, it } from 'vitest';
import { BANDS, PX_PER_STEP, bandFor, moveTarget } from './scrub';

describe('scrub', () => {
	it('picks a band by distance from the bar, above or below', () => {
		expect(bandFor(0).step).toBe(3);
		expect(bandFor(-39).step).toBe(3);
		expect(bandFor(40).step).toBe(15);
		expect(bandFor(-120).step).toBe(60);
		expect(bandFor(500).step).toBe(300);
	});

	it('moves one step per PX_PER_STEP pixels', () => {
		expect(moveTarget(100, PX_PER_STEP, BANDS[0], 1000)).toBe(103);
		expect(moveTarget(200, -2 * PX_PER_STEP, BANDS[2], 1000)).toBe(80);
	});

	it('stays within the Audiobook', () => {
		expect(moveTarget(10, -10 * PX_PER_STEP, BANDS[3], 1000)).toBe(0);
		expect(moveTarget(990, 10 * PX_PER_STEP, BANDS[3], 1000)).toBe(1000);
	});

	it('keeps the position when the band changes mid-drag', () => {
		let t = 500;
		t = moveTarget(t, PX_PER_STEP, bandFor(10), 10_000); // +3
		t = moveTarget(t, PX_PER_STEP, bandFor(150), 10_000); // +60
		expect(t).toBe(563);
	});
});

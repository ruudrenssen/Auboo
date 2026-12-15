import { describe, expect, it } from 'vitest';
import { newer, toProgress, toSaved } from './positions';

describe('newer', () => {
	const a = { track: 0, position: 10, savedAt: 1000 };
	const b = { track: 2, position: 5, savedAt: 2000 };
	it('picks the later save', () => {
		expect(newer(a, b)).toBe(b);
		expect(newer(b, a)).toBe(b);
	});
	it('keeps the local one on a tie', () => {
		const tie = { ...b, position: 99 };
		expect(newer(tie, b)).toBe(tie);
	});
	it('handles a missing side', () => {
		expect(newer(null, a)).toBe(a);
		expect(newer(a, null)).toBe(a);
		expect(newer(null, null)).toBeNull();
	});
});

it('round-trips between the API and local form', () => {
	const s = { track: 3, position: 12.5, savedAt: Date.UTC(2026, 11, 15, 12) };
	expect(toProgress(s)).toEqual({ track: 3, position: 12.5, savedAt: '2026-12-15T12:00:00.000Z' });
	expect(toSaved(toProgress(s))).toEqual(s);
});

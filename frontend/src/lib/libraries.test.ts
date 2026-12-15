import { describe, expect, it } from 'vitest';
import type { Library } from './api';
import { browsable } from './libraries';

const lib = (id: string, audiobookCount: number, scanning = false): Library => ({
	id,
	name: id,
	audiobookCount,
	scanning,
	lastScanAt: null
});

describe('browsable', () => {
	it('leaves out Libraries with no Audiobooks', () => {
		expect(browsable([lib('a', 3), lib('b', 0)]).map((l) => l.id)).toEqual(['a']);
	});

	it('keeps an empty Library that is being scanned or is open', () => {
		const libs = [lib('a', 3), lib('b', 0, true), lib('c', 0)];
		expect(browsable(libs, 'c').map((l) => l.id)).toEqual(['a', 'b', 'c']);
	});
});

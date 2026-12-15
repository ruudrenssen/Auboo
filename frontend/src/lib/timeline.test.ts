import { describe, expect, it } from 'vitest';
import { chapterAt, chapterStart, fromBookTime, toBookTime, totalDuration, trackStarts } from './timeline';
import type { Chapter, Track } from './api';

const track = (index: number, durationSeconds: number) =>
	({ index, durationSeconds, fileName: '', discFolder: null, sizeBytes: 0, mimeType: '', browserPlayable: true }) as Track;
const chapter = (index: number, trackIndex: number, startSeconds: number) =>
	({ index, trackIndex, startSeconds, title: `${index}`, durationSeconds: 0 }) as Chapter;

// Two Tracks of 100 s and 50 s; the first has two chapter marks.
const book = {
	tracks: [track(0, 100), track(1, 50)],
	chapters: [chapter(0, 0, 0), chapter(1, 0, 60), chapter(2, 1, 0)]
};

describe('timeline', () => {
	it('knows where Tracks start', () => {
		expect(trackStarts(book)).toEqual([0, 100]);
		expect(totalDuration(book)).toBe(150);
	});

	it('maps between Track and book time', () => {
		expect(toBookTime(book, { track: 1, position: 10 })).toBe(110);
		expect(fromBookTime(book, 110)).toEqual({ track: 1, position: 10 });
		expect(fromBookTime(book, 100)).toEqual({ track: 1, position: 0 });
		expect(fromBookTime(book, -5)).toEqual({ track: 0, position: 0 });
		expect(fromBookTime(book, 999)).toEqual({ track: 1, position: 50 });
	});

	it('finds the current Chapter', () => {
		expect(chapterStart(book, book.chapters[2])).toBe(100);
		expect(chapterAt(book, { track: 0, position: 59 })).toBe(0);
		expect(chapterAt(book, { track: 0, position: 60 })).toBe(1);
		expect(chapterAt(book, { track: 1, position: 0 })).toBe(2);
		expect(chapterAt({ tracks: book.tracks, chapters: [] }, { track: 0, position: 1 })).toBe(-1);
	});
});

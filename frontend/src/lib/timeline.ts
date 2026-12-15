// Maps between a position in one Track and a position in the whole Audiobook.
import type { Audiobook, Chapter } from './api';

type Book = Pick<Audiobook, 'tracks' | 'chapters'>;

export type Place = { track: number; position: number };

/** Start of each Track within the Audiobook, in seconds. */
export function trackStarts(book: Book): number[] {
	const starts: number[] = [];
	let t = 0;
	for (const track of book.tracks) {
		starts.push(t);
		t += track.durationSeconds;
	}
	return starts;
}

export function totalDuration(book: Book): number {
	return book.tracks.reduce((sum, t) => sum + t.durationSeconds, 0);
}

export function toBookTime(book: Book, place: Place): number {
	return (trackStarts(book)[place.track] ?? 0) + place.position;
}

/** The Track and position for a time in the whole Audiobook, clamped to its length. */
export function fromBookTime(book: Book, time: number): Place {
	const starts = trackStarts(book);
	const t = Math.max(0, Math.min(time, totalDuration(book)));
	for (let i = starts.length - 1; i >= 0; i--) {
		if (t >= starts[i]) return { track: i, position: Math.min(t - starts[i], book.tracks[i].durationSeconds) };
	}
	return { track: 0, position: 0 };
}

/** Start of a Chapter within the whole Audiobook. */
export function chapterStart(book: Book, chapter: Chapter): number {
	return (trackStarts(book)[chapter.trackIndex] ?? 0) + chapter.startSeconds;
}

/** Index of the Chapter playing at a place, or -1 when there are none. */
export function chapterAt(book: Book, place: Place): number {
	const t = toBookTime(book, place) + 0.25; // count a jump to a Chapter's start as inside it
	let found = -1;
	for (const ch of book.chapters) {
		if (chapterStart(book, ch) <= t) found = ch.index;
		else break;
	}
	return found;
}

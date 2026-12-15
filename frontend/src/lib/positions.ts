// The position in each Audiobook, kept per Listener in this browser and on the
// service. The service copy follows the Listener to other Players; the local
// copy keeps working when the network drops. Whichever was saved last wins.
import { getProgress, saveProgress, type Progress } from './api';
import type { Place } from './timeline';

export type Saved = Place & { savedAt: number };

const key = (listener: string, book: string) => `auboo:position:${listener}:${book}`;
/** Positions saved before Listeners existed: `auboo:position:<book>`. */
const OLD_KEY = /^auboo:position:([^:]+)$/;

let listener = '';

/** Called once the signed-in Listener is known. */
export function setListener(id: string) {
	listener = id;
}

export function readLocal(book: string): Saved | null {
	if (!listener) return null;
	try {
		return JSON.parse(localStorage.getItem(key(listener, book)) ?? 'null');
	} catch {
		return null;
	}
}

export function writeLocal(book: string, s: Saved) {
	if (listener) localStorage.setItem(key(listener, book), JSON.stringify(s));
}

export const toSaved = (p: Progress): Saved => ({ track: p.track, position: p.position, savedAt: Date.parse(p.savedAt) });
export const toProgress = (s: Saved): Progress => ({ track: s.track, position: s.position, savedAt: new Date(s.savedAt).toISOString() });

/** The later of two saves; the local one when they tie. */
export function newer(local: Saved | null, remote: Saved | null): Saved | null {
	if (!local) return remote;
	if (!remote) return local;
	return remote.savedAt > local.savedAt ? remote : local;
}

/** Sends a position to the service and keeps whatever wins there. Fails quietly: the local copy stays. */
export async function push(book: string, s: Saved, keepalive = false) {
	try {
		const stored = toSaved(await saveProgress(book, toProgress(s), keepalive));
		if (stored.savedAt > s.savedAt) writeLocal(book, stored);
	} catch {
		// offline: the next sync sends it
	}
}

/** Brings the local and service positions of a book together, and returns the winner. */
export async function sync(book: string): Promise<Saved | null> {
	const local = readLocal(book);
	let remote: Saved | null = null;
	try {
		const p = await getProgress(book);
		remote = p && toSaved(p);
	} catch {
		return local; // offline
	}
	if (local && (!remote || local.savedAt > remote.savedAt)) await push(book, local);
	else if (remote) writeLocal(book, remote);
	return newer(local, remote);
}

/** Uploads positions this browser saved before Listeners existed, once, to the
 * first Listener who signs in here. The service keeps whichever is newer. */
export async function adoptOldPositions() {
	if (!listener) return;
	const old: [string, string][] = [];
	for (let i = 0; i < localStorage.length; i++) {
		const k = localStorage.key(i)!;
		const m = OLD_KEY.exec(k);
		if (m) old.push([k, m[1]]);
	}
	for (const [k, book] of old) {
		try {
			const s: Saved = JSON.parse(localStorage.getItem(k)!);
			if (typeof s?.track === 'number' && typeof s.position === 'number') {
				writeLocal(book, newer(readLocal(book), s)!);
				await push(book, s);
			}
		} catch {
			// unreadable or no longer in the Library: drop it
		}
		localStorage.removeItem(k);
	}
	localStorage.removeItem('auboo:last-book');
}

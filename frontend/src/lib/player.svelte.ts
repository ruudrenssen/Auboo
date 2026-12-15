// The one audio player of the Web Player. It plays an Audiobook across its
// Tracks, seeks by Chapter, and saves the position to the Listener's account
// (with a local copy, see positions.ts), so it follows them to other Players.
import { coverUrl, getAudiobook, streamUrl, type Audiobook } from './api';
import { push, readLocal, sync, writeLocal, type Saved } from './positions';
import { chapterAt, chapterStart, fromBookTime, toBookTime, totalDuration, type Place } from './timeline';

const LAST_BOOK_KEY = (listener: string) => `auboo:last-book:${listener}`;
/** Playback speed stays per Player. */
const RATE_KEY = 'auboo:rate';
/** How often a playing position is sent to the service; pausing and seeking send at once. */
const PUSH_EVERY_MS = 15_000;

export type { Saved };
export const savedPosition = readLocal;

class Player {
	book = $state<Audiobook | null>(null);
	track = $state(0);
	position = $state(0); // seconds within the Track
	playing = $state(false);
	loading = $state(false);
	error = $state<string | null>(null);
	rate = $state(1);

	#audio: HTMLAudioElement | null = null;
	#offset = 0; // where a transcoded Stream started, in seconds
	#lastSave = 0;
	#lastPush = 0;
	#listener = '';

	get bookTime() {
		return this.book ? toBookTime(this.book, { track: this.track, position: this.position }) : 0;
	}
	get duration() {
		return this.book ? totalDuration(this.book) : 0;
	}
	get chapter() {
		if (!this.book) return null;
		const i = chapterAt(this.book, { track: this.track, position: this.position });
		return i >= 0 ? this.book.chapters[i] : null;
	}

	/** Called once the signed-in Listener is known, before the player bar attaches. */
	setListener(id: string) {
		this.#listener = id;
	}

	/** Called once by the player bar with its <audio> element. */
	attach(audio: HTMLAudioElement) {
		this.#audio = audio;
		this.rate = Number(localStorage.getItem(RATE_KEY)) || 1;
		audio.addEventListener('timeupdate', () => {
			this.position = this.#offset + audio.currentTime;
			this.#save();
		});
		audio.addEventListener('play', () => (this.playing = true));
		audio.addEventListener('pause', () => {
			this.playing = false;
			this.#save(true);
		});
		audio.addEventListener('waiting', () => (this.loading = true));
		audio.addEventListener('playing', () => (this.loading = false));
		audio.addEventListener('canplay', () => (this.loading = false));
		audio.addEventListener('ended', () => this.#nextTrack());
		audio.addEventListener('error', () => {
			if (audio.src) this.error = 'This Track could not be played.';
			this.loading = false;
		});
		this.#mediaSession();
		// Closing the tab or locking the phone: send the position while we still can.
		addEventListener('pagehide', () => this.#save(true, true));

		// Bring back the last Audiobook, paused where it was left on any Player.
		const last = localStorage.getItem(LAST_BOOK_KEY(this.#listener));
		if (last)
			getAudiobook(last).then(
				async (b) => {
					await sync(b.id);
					if (!this.book) this.open(b, false);
				},
				(e) => e?.status === 404 && localStorage.removeItem(LAST_BOOK_KEY(this.#listener))
			);
	}

	/** Opens an Audiobook at its saved position (or a given place). */
	open(book: Audiobook, autoplay = true, place?: Place) {
		this.book = book;
		this.error = null;
		localStorage.setItem(LAST_BOOK_KEY(this.#listener), book.id);
		const saved = place ?? savedPosition(book.id) ?? { track: 0, position: 0 };
		const track = Math.min(saved.track, book.tracks.length - 1);
		this.#load(track, saved.position, autoplay);
		this.#updateMetadata();
	}

	/** Stops playback and closes the Audiobook when the Listener signs out, saving where they were. */
	close() {
		this.#save(true, true);
		this.#audio?.pause();
		this.#audio?.removeAttribute('src');
		this.#audio?.load();
		this.book = null;
		this.playing = false;
		this.loading = false;
	}

	toggle() {
		if (!this.#audio || !this.book) return;
		if (this.#audio.paused) this.#audio.play().catch((e) => (this.error = String(e.message ?? e)));
		else this.#audio.pause();
	}

	/** Seeks to a time in the whole Audiobook. */
	seek(bookTime: number) {
		if (!this.book) return;
		const p = fromBookTime(this.book, bookTime);
		const audio = this.#audio!;
		const t = this.book.tracks[p.track];
		if (p.track === this.track && t.browserPlayable) {
			audio.currentTime = p.position;
			this.position = p.position;
		} else {
			this.#load(p.track, p.position, !audio.paused);
		}
		this.#save(true);
	}

	skip(seconds: number) {
		this.seek(this.bookTime + seconds);
	}

	playChapter(index: number) {
		if (!this.book) return;
		this.seek(chapterStart(this.book, this.book.chapters[index]));
		if (this.#audio?.paused) this.toggle();
	}

	nextChapter() {
		const c = this.chapter;
		if (this.book && c && c.index + 1 < this.book.chapters.length) this.playChapter(c.index + 1);
	}

	previousChapter() {
		const c = this.chapter;
		if (!this.book || !c) return;
		// Like a CD player: back to the start of this Chapter, or the one before if near its start.
		const into = this.bookTime - chapterStart(this.book, c);
		this.playChapter(into > 3 || c.index === 0 ? c.index : c.index - 1);
	}

	setRate(rate: number) {
		this.rate = rate;
		localStorage.setItem(RATE_KEY, String(rate));
		if (this.#audio) this.#audio.playbackRate = rate;
	}

	#load(track: number, position: number, autoplay: boolean) {
		const audio = this.#audio;
		const book = this.book;
		if (!audio || !book) return;
		const t = book.tracks[track];
		this.track = track;
		this.position = position;
		this.loading = true;
		this.error = null;
		this.#offset = t.browserPlayable ? 0 : position;
		audio.src = streamUrl(book.id, t, position);
		audio.playbackRate = this.rate;
		if (t.browserPlayable && position > 0) {
			audio.addEventListener('loadedmetadata', () => (audio.currentTime = position), { once: true });
		}
		if (autoplay) audio.play().catch(() => (this.loading = false));
		else this.loading = false;
	}

	#nextTrack() {
		if (!this.book) return;
		if (this.track + 1 < this.book.tracks.length) {
			this.#load(this.track + 1, 0, true);
		} else {
			this.playing = false;
			this.#save(true);
		}
	}

	/** Saves the position locally every 5 s, and to the service every 15 s, or at once when `now`. */
	#save(now = false, closing = false) {
		if (!this.book) return;
		const t = Date.now();
		if (!now && t - this.#lastSave < 5000) return;
		this.#lastSave = t;
		const saved: Saved = { track: this.track, position: this.position, savedAt: t };
		writeLocal(this.book.id, saved);
		if (now || t - this.#lastPush >= PUSH_EVERY_MS) {
			this.#lastPush = t;
			push(this.book.id, saved, closing);
		}
		// The lock screen shows the whole Audiobook, not just the Track.
		try {
			navigator.mediaSession?.setPositionState({
				duration: this.duration,
				position: Math.min(this.bookTime, this.duration),
				playbackRate: this.rate
			});
		} catch {
			// not supported everywhere
		}
	}

	#updateMetadata() {
		if (!('mediaSession' in navigator) || !this.book) return;
		const b = this.book;
		navigator.mediaSession.metadata = new MediaMetadata({
			title: b.title,
			artist: b.authors.join(', '),
			album: b.series?.name ?? '',
			artwork: b.hasCover ? [{ src: coverUrl(b.id, 512), sizes: '512x512', type: 'image/jpeg' }] : []
		});
	}

	// Lock-screen and headset controls.
	#mediaSession() {
		if (!('mediaSession' in navigator)) return;
		const ms = navigator.mediaSession;
		ms.setActionHandler('play', () => this.toggle());
		ms.setActionHandler('pause', () => this.toggle());
		ms.setActionHandler('seekbackward', (d) => this.skip(-(d.seekOffset ?? 15)));
		ms.setActionHandler('seekforward', (d) => this.skip(d.seekOffset ?? 30));
		ms.setActionHandler('previoustrack', () => this.previousChapter());
		ms.setActionHandler('nexttrack', () => this.nextChapter());
		try {
			ms.setActionHandler('seekto', (d) => d.seekTime !== undefined && this.seek(d.seekTime));
		} catch {
			// not supported everywhere
		}
	}
}

export const player = new Player();

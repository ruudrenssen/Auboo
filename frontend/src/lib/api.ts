// Client for the Auboo REST API (see docs/api/openapi.yaml).
export const API_BASE = '/api/v1';

export type Health = { status: 'ok'; version: string };

export type Library = {
	id: string;
	name: string;
	audiobookCount: number;
	scanning: boolean;
	lastScanAt: string | null;
};

export type SeriesRef = { id: string; name: string; position: number | null };
export type Series = { id: string; name: string; audiobookCount: number };

export type AudiobookSummary = {
	id: string;
	libraryId: string;
	title: string;
	authors: string[];
	narrators: string[];
	series: SeriesRef | null;
	durationSeconds: number;
	hasCover: boolean;
};

export type Track = {
	index: number;
	fileName: string;
	discFolder: string | null;
	durationSeconds: number;
	sizeBytes: number;
	mimeType: string;
	browserPlayable: boolean;
};

export type Chapter = {
	index: number;
	title: string;
	trackIndex: number;
	startSeconds: number;
	durationSeconds: number;
};

export type Audiobook = AudiobookSummary & {
	description: string | null;
	year: number | null;
	sizeBytes: number;
	tracks: Track[];
	chapters: Chapter[];
};

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

async function getJSON<T>(path: string, fetchFn: typeof fetch = fetch): Promise<T> {
	const res = await fetchFn(API_BASE + path);
	if (!res.ok) {
		let message = `The service responded ${res.status}`;
		try {
			message = (await res.json()).error?.message ?? message;
		} catch {
			// not JSON
		}
		throw new ApiError(res.status, message);
	}
	return res.json();
}

export const getHealth = (f?: typeof fetch) => getJSON<Health>('/health', f);

export const listLibraries = (f?: typeof fetch) =>
	getJSON<{ libraries: Library[] }>('/libraries', f).then((r) => r.libraries);

export type AudiobookQuery = { q?: string; seriesId?: string; author?: string; cursor?: string; limit?: number };

export function listAudiobooks(libraryId: string, query: AudiobookQuery = {}, f?: typeof fetch) {
	const params = new URLSearchParams();
	for (const [k, v] of Object.entries(query)) if (v !== undefined && v !== '') params.set(k, String(v));
	const qs = params.size ? `?${params}` : '';
	return getJSON<{ audiobooks: AudiobookSummary[]; nextCursor: string | null }>(
		`/libraries/${encodeURIComponent(libraryId)}/audiobooks${qs}`,
		f
	);
}

export const listSeries = (libraryId: string, f?: typeof fetch) =>
	getJSON<{ series: Series[] }>(`/libraries/${encodeURIComponent(libraryId)}/series`, f).then((r) => r.series);

export const getAudiobook = (id: string, f?: typeof fetch) =>
	getJSON<Audiobook>(`/audiobooks/${encodeURIComponent(id)}`, f);

export async function startScan(libraryId: string) {
	const res = await fetch(`${API_BASE}/libraries/${encodeURIComponent(libraryId)}/scan`, { method: 'POST' });
	if (!res.ok) throw new ApiError(res.status, `The service responded ${res.status}`);
}

export const coverUrl = (id: string, size?: number) =>
	`${API_BASE}/audiobooks/${encodeURIComponent(id)}/cover${size ? `?size=${size}` : ''}`;

export const downloadUrl = (id: string) => `${API_BASE}/audiobooks/${encodeURIComponent(id)}/download`;

export const trackDownloadUrl = (id: string, track: number) =>
	`${API_BASE}/audiobooks/${encodeURIComponent(id)}/tracks/${track}/download`;

/** Where to fetch a Track's audio. Browsers that can't play the original get AAC from `start`. */
export function streamUrl(id: string, track: Track, start = 0) {
	const base = `${API_BASE}/audiobooks/${encodeURIComponent(id)}/tracks/${track.index}/stream`;
	if (track.browserPlayable) return base;
	return `${base}?format=aac&bitrate=96${start > 0 ? `&start=${start.toFixed(1)}` : ''}`;
}

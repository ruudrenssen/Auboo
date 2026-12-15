// Client for the Auboo REST API (see docs/api/openapi.yaml).
export const API_BASE = "/api/v1";

export type Health = { status: "ok"; version: string };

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
    message: string,
  ) {
    super(message);
  }
}

async function failure(res: Response): Promise<ApiError> {
  let message = `The service responded ${res.status}`;
  try {
    message = (await res.json()).error?.message ?? message;
  } catch {
    // not JSON
  }
  return new ApiError(res.status, message);
}

async function getJSON<T>(
  path: string,
  fetchFn: typeof fetch = fetch,
): Promise<T> {
  const res = await fetchFn(API_BASE + path);
  if (!res.ok) throw await failure(res);
  return res.json();
}

/** Sends a change to the service, with an optional JSON body, and returns the JSON reply if any. */
async function send<T = void>(
  method: string,
  path: string,
  body?: unknown,
): Promise<T> {
  const res = await fetch(API_BASE + path, {
    method,
    headers:
      body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) throw await failure(res);
  // Some replies, such as 202 for a started Scan, have no body.
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export const getHealth = (f?: typeof fetch) => getJSON<Health>("/health", f);

export const listLibraries = (f?: typeof fetch) =>
  getJSON<{ libraries: Library[] }>("/libraries", f).then((r) => r.libraries);

export type AudiobookQuery = {
  q?: string;
  seriesId?: string;
  author?: string;
  cursor?: string;
  limit?: number;
};

export function listAudiobooks(
  libraryId: string,
  query: AudiobookQuery = {},
  f?: typeof fetch,
) {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query))
    if (v !== undefined && v !== "") params.set(k, String(v));
  const qs = params.size ? `?${params}` : "";
  return getJSON<{ audiobooks: AudiobookSummary[]; nextCursor: string | null }>(
    `/libraries/${encodeURIComponent(libraryId)}/audiobooks${qs}`,
    f,
  );
}

export const listSeries = (libraryId: string, f?: typeof fetch) =>
  getJSON<{ series: Series[] }>(
    `/libraries/${encodeURIComponent(libraryId)}/series`,
    f,
  ).then((r) => r.series);

export const getAudiobook = (id: string, f?: typeof fetch) =>
  getJSON<Audiobook>(`/audiobooks/${encodeURIComponent(id)}`, f);

export const startScan = (libraryId: string) =>
  send("POST", `/libraries/${encodeURIComponent(libraryId)}/scan`);

export const coverUrl = (id: string, size?: number) =>
  `${API_BASE}/audiobooks/${encodeURIComponent(id)}/cover${size ? `?size=${size}` : ""}`;

export const downloadUrl = (id: string) =>
  `${API_BASE}/audiobooks/${encodeURIComponent(id)}/download`;

export const trackDownloadUrl = (id: string, track: number) =>
  `${API_BASE}/audiobooks/${encodeURIComponent(id)}/tracks/${track}/download`;

/** Where to fetch a Track's audio. Browsers that can't play the original get AAC from `start`. */
export function streamUrl(id: string, track: Track, start = 0) {
  const base = `${API_BASE}/audiobooks/${encodeURIComponent(id)}/tracks/${track.index}/stream`;
  if (track.browserPlayable) return base;
  return `${base}?format=aac&bitrate=96${start > 0 ? `&start=${start.toFixed(1)}` : ""}`;
}

// Listeners and Sessions (ADR 0005, ADR 0006). The Session lives in an HttpOnly
// cookie that the browser sends with every API call, streams and downloads included.

export type Listener = {
  id: string;
  name: string;
  admin: boolean;
  allLibraries: boolean;
  /** The Admin's "May import playlists" tick (ADR 0010). */
  mayImport: boolean;
  /** May do Playlist Imports: Admins, and Listeners with mayImport. */
  importer: boolean;
  createdAt: string;
};
/** A Listener as an Admin sees them, with the Libraries they were given. */
export type ListenerWithAccess = Listener & { libraryIds: string[] };

export const getSetup = (f?: typeof fetch) =>
  getJSON<{ needed: boolean }>("/setup", f);
export const setup = (name: string, password: string) =>
  send<Listener>("POST", "/setup", { name, password });
export const signIn = (name: string, password: string) =>
  send<Listener>("POST", "/session", { name, password });
export const signOut = () => send("DELETE", "/session");
export const getMe = (f?: typeof fetch) => getJSON<Listener>("/me", f);
export const changePassword = (currentPassword: string, newPassword: string) =>
  send("PUT", "/me/password", { currentPassword, newPassword });

export const listListeners = (f?: typeof fetch) =>
  getJSON<{ listeners: ListenerWithAccess[] }>("/listeners", f).then(
    (r) => r.listeners,
  );
export const createListener = (
  name: string,
  password: string,
  admin: boolean,
) => send<Listener>("POST", "/listeners", { name, password, admin });
export const deleteListener = (id: string) =>
  send("DELETE", `/listeners/${encodeURIComponent(id)}`);
export const resetListenerPassword = (id: string, password: string) =>
  send("PUT", `/listeners/${encodeURIComponent(id)}/password`, { password });

/** Sets which Libraries a Listener sees: all of them (including new ones), or only those listed. */
export const setLibraryAccess = (
  id: string,
  allLibraries: boolean,
  libraryIds: string[],
) =>
  send("PUT", `/listeners/${encodeURIComponent(id)}/access`, {
    allLibraries,
    libraryIds,
  });

/** Lets a Listener do Playlist Imports, or not (ADR 0010). */
export const setMayImport = (id: string, mayImport: boolean) =>
  send("PUT", `/listeners/${encodeURIComponent(id)}/import`, { mayImport });

/** Passwords need at least this many characters (the service checks too). */
export const MIN_PASSWORD_LENGTH = 8;

// Pairing and "Your Players" (ADR 0003, ADR 0007).

export type PlayerKind = "app" | "device" | "browser";
export type PlayerEntry = {
  id: string;
  kind: PlayerKind;
  name: string;
  /** The Player making this request: this browser. */
  current: boolean;
  createdAt: string;
  lastUsedAt: string;
};
export type WaitingPlayer = { id: string; name: string; createdAt: string };

export const listPlayers = (f?: typeof fetch) =>
  getJSON<{ players: PlayerEntry[] }>("/players", f).then((r) => r.players);
export const renamePlayer = (id: string, name: string) =>
  send("PATCH", `/players/${encodeURIComponent(id)}`, { name });
/** Unpairs an App or Device, or signs out a browser. */
export const removePlayer = (id: string) =>
  send("DELETE", `/players/${encodeURIComponent(id)}`);

export const listWaitingPlayers = (f?: typeof fetch) =>
  getJSON<{ waiting: WaitingPlayer[] }>("/pair/waiting", f).then(
    (r) => r.waiting,
  );
/** Pairs an App or Device to you, by the Pairing Code it shows or, without a screen, by picking it. */
export const confirmPairing = (
  by: { userCode: string } | { requestId: string },
  name?: string,
) =>
  send<{ name: string; kind: PlayerKind }>("POST", "/pair/confirm", {
    ...by,
    name,
  });

// Positions follow the Listener between Players; the most recent save wins.

export type Progress = { track: number; position: number; savedAt: string };
export type ContinueEntry = {
  audiobook: AudiobookSummary;
  progress: Progress;
  bookSeconds: number;
};

export const getProgress = (id: string, f?: typeof fetch) =>
  getJSON<{ progress: Progress | null }>(
    `/audiobooks/${encodeURIComponent(id)}/progress`,
    f,
  ).then((r) => r.progress);

/** Saves a position and returns the one stored, which is newer if another Player saved later.
 * keepalive lets the save finish while the page is closing. */
export async function saveProgress(
  id: string,
  p: Progress,
  keepalive = false,
): Promise<Progress> {
  const res = await fetch(
    `${API_BASE}/audiobooks/${encodeURIComponent(id)}/progress`,
    {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(p),
      keepalive,
    },
  );
  if (!res.ok) throw await failure(res);
  return (await res.json()).progress;
}

export const listContinue = (f?: typeof fetch) =>
  getJSON<{ audiobooks: ContinueEntry[] }>("/me/continue", f).then(
    (r) => r.audiobooks,
  );

# Single-video import Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let an Importer import one YouTube video as a new one-Track Audiobook, ask "only this video / whole playlist" for links that have both, and keep YouTube chapters in the m4a.

**Architecture:** The link decides the kind. `importer.ParseLink` reads the video id and list id from a YouTube link; the API takes an explicit `kind` and the Import stores it. For a video the Importer gets the title from YouTube oEmbed (metube `/browse` refuses videos), reserves a folder and hands the video to metube like a playlist; progress tracking by folder is unchanged. The page mirrors `ParseLink` and shows the choice when both ids are present.

**Tech Stack:** Go 1.24 service (SQLite store, `net/http`), SvelteKit Web Player (vitest), metube sidecar in Compose.

**Spec:** `docs/superpowers/specs/2026-12-18-single-video-import-design.md`

## Global Constraints

- Accepted hosts stay exactly: `youtube.com`, `www.youtube.com`, `m.youtube.com`, `music.youtube.com`, `youtu.be`; scheme http or https.
- List id: `^[A-Za-z0-9_-]{2,64}$` (unchanged). Video id: `^[A-Za-z0-9_-]{11}$`.
- Normalized URLs: playlist `https://www.youtube.com/playlist?list=<id>`, video `https://www.youtube.com/watch?v=<id>`.
- Kinds: `"playlist"` and `"video"`; existing Imports are `"playlist"`.
- Choice copy (Rudy): `This video is part of a playlist.` buttons `Only this video` / `Whole playlist`.
- Page heading: `Import from YouTube`.
- metube `/add` always sends `"audio_tags": "with_cover"` (that is what embeds chapters and cover).
- Keep `golang.org/x/crypto` <= v0.45 (Dockerfile uses Go 1.24); add no Go or npm dependencies.

## Review Focus

- A link with both `v=` and `list=` posted without `kind` (old page, script): the service must refuse with 400 code `choose_kind`, not guess. Test in Task 3.
- `youtu.be/<id>?list=…`, `/shorts/<id>`, `/live/<id>`, `music.youtube.com/watch?v=` links: video id found. Test in Task 1 and the TS mirror in Task 4.
- oEmbed unreachable or 401/404 (private, age-restricted, or no network): the import still runs, folder `YouTube video <id>`. Test in Task 2.
- Two imports of the same video into one Library: second gets `<title> (2)` (existing `reserveFolder`), no clash. Test in Task 2.
- A service restart with an old database: the `kind` column is added and old rows read as `"playlist"`. Test in Task 2.

---

### Task 1: Parse YouTube links

**Files:**
- Create: `backend/internal/importer/link.go`
- Modify: `backend/internal/importer/importer.go` (remove `PlaylistURL`, `ErrNotAPlaylist`, `playlistID`)
- Test: `backend/internal/importer/importer_test.go` (replace `TestPlaylistURL` with `TestParseLink`, `TestResolve`)

**Interfaces:**
- Produces:
  - `type Link struct { VideoID, ListID string }`
  - `func ParseLink(raw string) (Link, error)`; error `ErrNotYouTube` when neither id is found or host/scheme is wrong.
  - `func (l Link) VideoURL() string`, `func (l Link) PlaylistURL() string`
  - `const KindVideo = "video"; const KindPlaylist = "playlist"` in package `importer` (Task 2 adds `store.ImportVideo`/`store.ImportPlaylist` with the same values).
  - `func Resolve(raw, kind string) (resolvedKind, url string, err error)`; errors `ErrNotYouTube`, `ErrChooseKind` (both ids, kind empty), `ErrWrongKind` (kind asks for an id the link lacks or kind is unknown).

- [ ] **Step 1: Write the failing tests**

```go
func TestParseLink(t *testing.T) {
	cases := map[string]Link{
		"https://www.youtube.com/playlist?list=PLabc_-1":            {ListID: "PLabc_-1"},
		" https://youtube.com/watch?v=dQw4w9WgXcQ&list=PLx&index=2 ": {VideoID: "dQw4w9WgXcQ", ListID: "PLx"},
		"https://youtu.be/dQw4w9WgXcQ?list=PLshare":                 {VideoID: "dQw4w9WgXcQ", ListID: "PLshare"},
		"https://youtu.be/dQw4w9WgXcQ":                              {VideoID: "dQw4w9WgXcQ"},
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":                {VideoID: "dQw4w9WgXcQ"},
		"https://www.youtube.com/live/dQw4w9WgXcQ?si=x":             {VideoID: "dQw4w9WgXcQ"},
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ":             {VideoID: "dQw4w9WgXcQ"},
	}
	// for each: ParseLink(in) == want, nil
	bad := []string{"", "dQw4w9WgXcQ", "https://www.youtube.com/watch?v=short",
		"https://evil.example/watch?v=dQw4w9WgXcQ", "https://youtube.com.evil.example/playlist?list=PLabc",
		"ftp://youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/"}
	// for each: errors.Is(err, ErrNotYouTube)
}

func TestResolve(t *testing.T) {
	// "https://youtu.be/dQw4w9WgXcQ", ""          -> "video", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", nil
	// "https://youtube.com/playlist?list=PLx", "" -> "playlist", "https://www.youtube.com/playlist?list=PLx", nil
	// both ids, ""         -> ErrChooseKind
	// both ids, "video"    -> "video", watch URL
	// both ids, "playlist" -> "playlist", playlist URL
	// video only, "playlist" -> ErrWrongKind; any link, "album" -> ErrWrongKind
}
```

- [ ] **Step 2: Run and see them fail**

Run: `cd backend && go test ./internal/importer -run 'TestParseLink|TestResolve'`
Expected: FAIL, `undefined: ParseLink`.

- [ ] **Step 3: Implement in `link.go`**

Video id from `v=` query, or the first path segment on `youtu.be`, or the segment after `/shorts/` or `/live/`. Remove `PlaylistURL` and fix its one caller in `api/imports.go` only enough to compile (`Resolve(body.URL, importer.KindPlaylist)`); Task 3 does the rest.

- [ ] **Step 4: Run tests**

Run: `cd backend && go test ./internal/importer ./internal/api`
Expected: PASS.

- [ ] **Step 5: Commit** `Parse video and playlist YouTube links`

---

### Task 2: Store the kind and import single videos

**Files:**
- Modify: `backend/internal/store/imports.go` (column, migration, `Kind` field, `CreateImport` param)
- Modify: `backend/internal/store/store.go` (call `migrateImports` where `migrateListeners` is called)
- Create: `backend/internal/importer/oembed.go`
- Modify: `backend/internal/importer/importer.go` (`Start`, `begin`, `FolderName`)
- Modify: `backend/internal/importer/metube.go` (`Add` sends `audio_tags`)
- Modify: `backend/cmd/auboo/main.go` (wire `Titles: &importer.OEmbed{}`)
- Test: `backend/internal/store/imports_test.go` (new), `backend/internal/importer/importer_test.go`

**Interfaces:**
- Consumes: `Link`, `Resolve` from Task 1.
- Produces:
  - `store.ImportPlaylist = "playlist"`, `store.ImportVideo = "video"`; `Import.Kind string`
  - `func (s *Store) CreateImport(ctx, listenerID, libraryID, kind, url string, now time.Time) (Import, error)`
  - `type VideoTitles interface { VideoTitle(ctx context.Context, videoURL string) (string, error) }`; `Importer.Titles VideoTitles`
  - `type OEmbed struct { Base string; HTTP *http.Client }` implementing it; Base default `https://www.youtube.com/oembed`, request `?format=json&url=<videoURL>`, reads JSON `title`, 10 s timeout.
  - `func (im *Importer) Start(ctx context.Context, listenerID string, lib library.Library, kind, url string) (store.Import, error)`
  - `func FolderName(title, fallback string) string` (fallback replaces the hard-coded `"YouTube playlist "` prefix logic: empty or `@`-leading names become `fallback` + rest, trimmed).

- [ ] **Step 1: Write the failing tests**

```go
// store/imports_test.go
func TestCreateImportKeepsKind(t *testing.T)        // CreateImport(..., "video", u, now); Import(id).Kind == "video"
func TestOldImportsTableGetsKind(t *testing.T)       // create the old imports table without kind, insert a row, open the Store: row reads Kind == "playlist"

// importer/importer_test.go, using a fake Metube and fake VideoTitles
func TestVideoImportUsesVideoTitle(t *testing.T)     // titles -> "Dune, Part 1"; Start(kind video); after begin: Folder "Dune, Part 1", Total 1, Status downloading; fake Metube.Add got (watch URL, lib.Name+"/Dune, Part 1"); Browse not called
func TestVideoImportWithoutTitle(t *testing.T)       // titles returns error; Folder == "YouTube video dQw4w9WgXcQ", still downloading
func TestSameVideoTwiceGetsSecondFolder(t *testing.T) // two Starts, same title, same Library -> "Dune, Part 1" and "Dune, Part 1 (2)"
func TestVideoImportFinishes(t *testing.T)           // History has one finished item in the folder -> Status done, Done 1
func TestFolderName(t *testing.T)                    // existing cases with fallback "YouTube playlist "; "" with "YouTube video x" -> "YouTube video x"
// metube client test (httptest server): Add body has "audio_tags":"with_cover"
```

- [ ] **Step 2: Run and see them fail**

Run: `cd backend && go test ./internal/store ./internal/importer`
Expected: FAIL to compile (`Kind`, `Titles`, new `Start` signature).

- [ ] **Step 3: Implement**

Migration: `ALTER TABLE imports ADD COLUMN kind TEXT NOT NULL DEFAULT 'playlist'` when `pragma_table_info('imports')` lacks it (same pattern as `migrateListeners`); add `i.kind` to `importCols`/`scanImport`. In `begin`: for `ImportVideo` skip `Browse`, set `Total = 1`, title from `Titles` (nil Titles or error → empty title, log at Info), fallback `"YouTube video " + videoID`. Playlist path unchanged except `FolderName(title, "YouTube playlist ")`. Log lines say "youtube import" rather than "playlist import".

- [ ] **Step 4: Run tests**

Run: `cd backend && go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit** `Import a single YouTube video as its own Audiobook`

---

### Task 3: API takes the kind

**Files:**
- Modify: `backend/internal/api/imports.go`
- Modify: `docs/api/` (the file that documents `POST /imports`; add `kind` and the `kind` field of an Import)
- Test: `backend/internal/api/imports_test.go`

**Interfaces:**
- Consumes: `importer.Resolve`, `Importer.Start(ctx, l, lib, kind, url)`.
- Produces: `POST /imports` body `{url, libraryId, kind?: "video"|"playlist"}`; Import JSON gains `"kind"`.
  Errors: `ErrNotYouTube` → 400 `invalid` "Paste the link of a YouTube video or playlist"; `ErrChooseKind` → 400 `choose_kind` "This video is part of a playlist: choose the video or the whole playlist"; `ErrWrongKind` → 400 `invalid` "That link has no such video or playlist".

- [ ] **Step 1: Write the failing tests** (extend `fakeMetube` so `/add` records the URL)

```go
func TestStartVideoImport(t *testing.T)       // POST {url:"https://youtu.be/dQw4w9WgXcQ", libraryId} -> 202, body.kind=="video"; metube /add got the watch URL
func TestBothIdsNeedKind(t *testing.T)        // POST watch?v=…&list=PLx without kind -> 400, code "choose_kind"; with kind "playlist" -> 202, kind "playlist", /add got the playlist URL
func TestNotYouTubeRefused(t *testing.T)      // "https://vimeo.com/1" -> 400 "invalid"
```

- [ ] **Step 2: Run and see them fail**

Run: `cd backend && go test ./internal/api -run 'Video|Kind|NotYouTube'`
Expected: FAIL.

- [ ] **Step 3: Implement** the body field, the error mapping above and `Kind` in `importJSON`. Log "youtube import requested" with kind.

- [ ] **Step 4: Run tests**

Run: `cd backend && go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit** `Let the Import API take a video or a playlist`

---

### Task 4: Import page asks when a link has both

**Files:**
- Modify: `frontend/src/lib/api.ts` (replace `looksLikePlaylist`, add `kind` to `PlaylistImport` and `startImport`)
- Rename/modify: `frontend/src/lib/playlist.test.ts` → `frontend/src/lib/youtube-link.test.ts`
- Modify: `frontend/src/routes/import/+page.svelte`, `frontend/src/routes/+layout.svelte` (nav label if it says "playlist")

**Interfaces:**
- Consumes: API from Task 3.
- Produces:
  - `export type ImportKind = "video" | "playlist"`
  - `export function youtubeLink(text: string): { video: boolean; playlist: boolean } | null` (same rules as `ParseLink`; null when neither)
  - `export const startImport = (url: string, libraryId: string, kind: ImportKind) => …`
  - `PlaylistImport.kind: ImportKind`

- [ ] **Step 1: Write the failing tests**

```ts
describe("youtubeLink", () => {
  it("finds the video and the list", () => {
    expect(youtubeLink("https://www.youtube.com/playlist?list=PLabc_-1")).toEqual({ video: false, playlist: true });
    expect(youtubeLink(" https://youtube.com/watch?v=dQw4w9WgXcQ&list=PLx ")).toEqual({ video: true, playlist: true });
    expect(youtubeLink("https://youtu.be/dQw4w9WgXcQ")).toEqual({ video: true, playlist: false });
    expect(youtubeLink("https://www.youtube.com/shorts/dQw4w9WgXcQ")).toEqual({ video: true, playlist: false });
  });
  it("refuses anything else", () => {
    for (const u of ["", "PLabc", "https://www.youtube.com/watch?v=short",
      "https://evil.example/watch?v=dQw4w9WgXcQ", "https://youtube.com.evil.example/playlist?list=PLabc"])
      expect(youtubeLink(u), u).toBeNull();
  });
});
```

- [ ] **Step 2: Run and see them fail**

Run: `cd frontend && npx vitest run src/lib/youtube-link.test.ts`
Expected: FAIL, `youtubeLink` not exported.

- [ ] **Step 3: Implement** the helper, then the page:
  - Heading `Import from YouTube`; intro: "Paste the link of a YouTube video or playlist. A video becomes an Audiobook with one Track; a playlist becomes an Audiobook with one Track per video, in playlist order." Label `YouTube link`, placeholder `https://www.youtube.com/watch?v=…`.
  - Kind state resets when the link changes. Both ids → under the field the line `This video is part of a playlist.` and two toggle buttons `Only this video` / `Whole playlist` (`aria-pressed`); Import button disabled until one is picked. One id → kind set from it, no choice shown.
  - Invalid hint: "That isn't a YouTube video or playlist link yet."
  - Status `starting`: "Reading the video…" or "Reading the playlist…" by `i.kind`. Running total: "1 import running" / "N imports running". Fallback title "YouTube video" / "YouTube playlist" by kind.

- [ ] **Step 4: Run checks**

Run: `cd frontend && npx vitest run && npm run check`
Expected: PASS, 0 errors. Then run the page end to end (see project memory dev-testing) with a fake or real metube and take a phone-width screenshot of the choice into `/mnt/project-files/screenshots/import-choice.png`.

- [ ] **Step 5: Commit** `Ask on the Import page whether to take the video or the playlist`

---

### Task 5: Compose, docs and the chapter check

**Files:**
- Modify: `docker-compose.yml` (metube env: `OUTPUT_TEMPLATE: "%(title)s.%(ext)s"`, comment that single videos land in `<Library Folder>/<video title>/`)
- Modify: `CONTEXT.md` (Playlist Import → **YouTube Import**, covering a video or a playlist; keep "Playlist Import" as an _Avoid_ alias), `README.md`, `docs/ROADMAP.md`
- Create: `docs/adr/0012-single-videos-and-youtube-chapters.md` (the link decides the kind and asks when both; a video is its own Audiobook; chapters via metube's `audio_tags`; title via oEmbed)

- [ ] **Step 1: Chapter check.** In a scratch dir, `pip install yt-dlp` and run `yt-dlp -x --audio-format m4a --embed-metadata -o '%(title)s.%(ext)s' <a short YouTube video with chapters>` then `ffprobe -show_chapters` on the result. Expected: chapter entries listed. If YouTube is unreachable from the container, say so in the PR and leave it for Rudy's first real import.
- [ ] **Step 2:** Update the files above.
- [ ] **Step 3:** `cd backend && go test ./... && cd ../frontend && npx vitest run && npm run check` — all PASS.
- [ ] **Step 4: Commit** `Document YouTube Import of single videos and chapters`

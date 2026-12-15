# Auboo service

The back end: a Go HTTP service that serves the REST API in [`../docs/api/openapi.yaml`](../docs/api/openapi.yaml).

```sh
go test ./...
AUBOO_LIBRARY_DIR=/path/to/audiobooks AUBOO_DATA_DIR=/tmp/auboo go run ./cmd/auboo
curl localhost:8080/api/v1/health
go run ./cmd/auboo reset-password <name>   # new random password for a Listener
```

Every route except `/health`, `/setup`, `POST /session` and the two Pairing calls an App or Device makes needs a signed-in Listener: the Web Player's `auboo_session` cookie (HttpOnly, SameSite=Lax, 90 days, renewed daily while used; ADR 0006), or a token as `Authorization: Bearer` (a Session's, or a Paired Player's own). Only a SHA-256 of each token is stored; passwords are bcrypt hashes. After 10 wrong passwords from one address in 15 minutes, sign-in from it waits. Admin routes (`/listeners`, Scans) answer 403 to other Listeners. A Listener only sees Libraries they have Library Access to (or all, with `allLibraries`); anything in another Library answers 404, so it doesn't reveal that it exists. Admins see every Library.

| Variable | Default | Meaning |
|---|---|---|
| `AUBOO_LISTEN` | `:8080` | Address to listen on |
| `AUBOO_LIBRARY_DIR` | `/library` | Folder holding the Library Folders (only written to when an Admin adds a Library) |
| `AUBOO_DATA_DIR` | `/data` | Writable folder for the Library index and caches |
| `AUBOO_SCAN_INTERVAL` | `30m` | How often to rescan every Library (`0` = only at start). An Admin can also start a Scan with `POST /api/v1/libraries/{id}/scan` |

## Pairing an App or Device

Apps and Devices never ask for a password (ADR 0003). They follow the OAuth device authorization grant (RFC 8628):

1. `POST /api/v1/pair` with `{"name": "Auboo e-paper 3F2A", "kind": "device", "hasScreen": false}` returns a secret `deviceCode`, a Pairing Code such as `KDTW-MBQZ`, and `verificationUriComplete` (`/pair?code=KDTW-MBQZ`) for a QR code.
2. A Player with a screen shows the code. A Device without one appears under **Players waiting nearby** on the Web Player's Pair page for 5 minutes (ADR 0007).
3. The Player polls `POST /api/v1/pair/token` with `{"deviceCode": …}` every 5 seconds. It gets `202` until a Listener confirms, then `200` with its own `token` (only once), or `410` after 10 minutes.
4. From then on it sends `Authorization: Bearer <token>`. Unpairing it under **Your Players** cancels just that token.

Only the hashes of device codes and tokens are stored. `internal/api/pair_test.go` drives a fake App and Device through these steps.

## Position

`PUT /api/v1/audiobooks/{id}/progress` saves a Listener's Track and position with the time the Player reached it; the most recent save wins, so a Player that was offline can't move anyone back. The Web Player saves locally every 5 seconds, sends it every 15 seconds while playing and at once on pause, seek or closing the page, and on opening an Audiobook takes whichever copy is newer. Playback speed stays per Player.

## How the scanner reads the Library

Each top-level folder of `AUBOO_LIBRARY_DIR` is a Library. Inside it, following `CONTEXT.md` and ADR 0004:

- a folder with audio files is one Audiobook, together with its Disc Folders (`Disc 1`, `CD2`, `Part 3`, `Deel 1`…);
- audio files directly in the Library Folder are one Audiobook each;
- a folder whose sub-folders are Audiobooks is their Series, unless it is named after the Author; a leading number in the book folder (`03 - …`, `Book 3`) is its position;
- otherwise Series comes from tags (`series`/`mvnm`, `series-part`/`mvin`).

Titles come from the `album` tag (or `title` for a single file), else the folder or file name. Authors come from `album_artist`/`artist`, narrators from `narrator`/`composer`. Chapter marks inside a file are used when present; otherwise each Track is one Chapter. The Cover is `cover.jpg`/`folder.jpg` (or any image) next to the Tracks, else a picture embedded in a Track.

Unchanged files (same size and modification time) are not read again, so rescans are cheap. Hidden folders, Synology `@eaDir` and `#recycle` are skipped.

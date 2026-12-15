---
status: accepted
---
# metube runs as a sidecar in Auboo's Compose file

`docker compose up` starts metube (github.com/alexta69/metube) next to the service and the Web Player. It has no published port: only the service talks to it, over Compose's internal network, through metube's HTTP API (`POST /add`, `GET /history`). The service sets everything an import depends on, such as audio-only downloads, the target folder and the file-name template from ADR 0008, so a Playlist Import looks the same on every install. metube runs as user 1000 (Compose `user:`), the user the service already runs as, so everything it creates in the audiobook folder belongs to that user. When all of an import's Tracks are done, the service starts a Scan of that Library, so the Audiobook appears without waiting for the next scheduled Scan.

`AUBOO_METUBE_URL` points the service at another metube instead; leaving it empty with the sidecar removed turns Playlist Import off and hides the page.

## Considered Options

- **Only use an existing metube that the person already runs**: no extra container, but its download folder, templates and permissions must be set up by hand to match, and mistakes show up as Audiobooks in the wrong order or in the wrong place.
- **Call yt-dlp from the service directly**: one container less, but the service image would carry Python and yt-dlp, and keeping yt-dlp current, which YouTube changes force often, is exactly what metube's frequent releases already do.

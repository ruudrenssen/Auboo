# Auboo
Audiobook service hosted on the local network. Clients can stream or download audiobooks from the server. Every player, whether it's an app or a ESP-device, has its own git submodule

## How to play an audiobook?
- Stream via http in the browser
- App as player
  - iOs app
  - Android app
  - PWA
- Device as player
  - A LILYGO T5-4.7-S3 E-Paper Pro ESP32-S3 SX1262 LoRa 915 Mhz
  - DSTIKE Deauther Monster V5 turned into an audiobook player (ESP8266)

## Build plan
Start with the main service. Once authentication and streaming are available, players (submodules) can be added

## Repository layout
- `backend/`: the service, in Go (ADR 0002)
- `frontend/`: the Web Player, in SvelteKit, served by Caddy (ADR 0001)
- `docs/api/openapi.yaml`: the REST API every Player uses
- `players/esp8266/`: firmware for the DSTIKE Deauther Monster V5 Device (see its README). It will move to its own repository as a submodule.
- `CONTEXT.md` and `docs/adr/`: domain glossary and decisions

## Getting started

### 1. Prerequisites
- Docker Desktop (Mac/Windows), or Docker Engine with the Compose plugin (Linux, NAS, Raspberry Pi)
- Git, with access to this repository

### 2. Clone
```sh
git clone https://github.com/ruudrenssen/Auboo.git
cd Auboo
```

### 3. Lay out your audiobook folder
Each top-level folder is a Library; Audiobooks go inside those (see `CONTEXT.md` and ADR 0004):

```
/path/to/audiobooks/
  Fiction/
    Dune/Disc 1/01.mp3 …            → one Audiobook (Disc Folders merge)
    Discworld/01 - Colour of Magic/  → Series "Discworld", #1
    Short Stories.m4b                → one Audiobook
  Kids/
    The Gruffalo/1.mp3
```

### 4. Point Compose at it
Create a `.env` file next to `docker-compose.yml`:

```
AUBOO_LIBRARY=/path/to/audiobooks
AUBOO_PORT=8080
```

Without `AUBOO_LIBRARY` (or without a `.env` at all), Compose uses the `audiobooks/` folder in this repository, which starts empty: add Libraries from the Web Player's **Libraries** page, or put folders in it. If the folder `AUBOO_LIBRARY` names doesn't exist yet, the service creates it at start.

### 5. Build and start
```sh
docker compose up -d --build
```

Use `--build` while the repository is private: the `ghcr.io` images are private too, so a plain `up` would try to pull them and fail without a GHCR login. Images are built for amd64, arm64 and armv7, so the same setup works on a NAS, a Raspberry Pi or a home server.

### 6. Open the Web Player and create the Admin
<http://localhost:8080>, or `http://<host-ip>:8080` from another device on your network.

The first visit shows **Setup**: pick a name and password for the Admin (ADR 0005). The Admin adds and removes Libraries under **Libraries** (removing only unlists one; its books stay on disk, ADR 0011) and adds the other Listeners under **Listeners**, and ticks which Libraries each one sees (Library Access). A new Listener sees no Library until then. An existing install shows Setup once after updating to this version. Every Player now needs to be signed in; a browser stays signed in for 90 days while it is used (ADR 0006). Apps and Devices pair without a password: open **Players → Pair a Player** and enter the code they show, or pick a Device without a screen from **Players waiting nearby** (ADR 0003, ADR 0007). Your place in each Audiobook is saved to your account, so you can pause on one Player and resume on another; **Continue listening** at the top of the Library shows what you're part-way through.

Forgot the Admin password? Reset it from the host, which prints a new one and signs that Listener out everywhere:

```sh
docker compose exec service auboo reset-password <name>
```

### 7. YouTube Import (videos and playlists)
Compose also starts [metube](https://github.com/alexta69/metube), which downloads YouTube videos and playlists for **YouTube Import** (ADR 0009). Open **Import** in the Web Player, paste a video or playlist link and pick a Library; the page shows each import's progress and a **Listen** button when it's done. A video becomes an Audiobook with one Track; a playlist becomes one Audiobook with one Track per video in playlist order (ADR 0008). For a link to a video inside a playlist, the page asks whether you want only that video or the whole playlist. YouTube chapters end up as Chapters (ADR 0012). The service looks up a single video's title at youtube.com to name its folder; without it the folder is called "YouTube video <id>". Admins can always import; other Listeners need the **May import from YouTube** tick on the Listeners page (ADR 0010). metube has no port of its own: only the service talks to it.

metube writes into your audiobook folder as user 1000, so that folder must be writable by that user (`chown -R 1000:1000 /path/to/audiobooks`, or the NAS equivalent). It keeps its queue in a hidden `.metube` folder there. The service itself only creates the empty folder of a Library an Admin adds; it never changes or deletes files. To turn YouTube Import off, remove the `metube` service and set `AUBOO_METUBE_URL=` (empty) in `.env`. To use a metube you already run instead, set `AUBOO_METUBE_URL` to it and copy the metube settings from `docker-compose.yml`, because the file names and folders depend on them.

### 8. Check the scan
```sh
docker compose logs service | grep "scan finished"   # one line per Library, with its Audiobook count
```

New files are picked up every 30 minutes (`AUBOO_SCAN_INTERVAL`), or at once with **Rescan** in the Web Player (Admins only).

### Common pitfalls
- **Files loose in the audiobook folder are ignored.** They must sit inside a Library folder such as `Fiction/`.
- **Empty Library:** the service runs as user 1000, so the folder must be readable by that user (`chmod -R a+rX /path/to/audiobooks`).
- **Port 8080 in use:** change `AUBOO_PORT` in `.env`.
- **Windows paths:** use forward slashes, such as `C:/Users/you/Audiobooks`.
- **Synology:** use the real share path, such as `/volume1/audiobooks`; `@eaDir` folders are skipped.
- **YouTube Import fails with "metube could not be reached":** check `docker compose logs metube`. If imports end with permission errors, the audiobook folder isn't writable by user 1000.
- **"Permission denied: '/tmp/metube/…'" after the first version of YouTube Import (then called Playlist Import):** metube used to create its folders as root. Update, then run `sudo chown -R 1000:1000 /path/to/audiobooks/.metube` once (or delete that folder) and `docker compose up -d`.
- **After pulling new code:** run `docker compose up -d --build` again.

### TrueNAS Community Edition
Install Auboo as a custom app from [`deploy/truenas/auboo.yaml`](deploy/truenas/auboo.yaml). [`docs/truenas.md`](docs/truenas.md) walks through GHCR access, datasets and permissions, the install and updating.

### Without Docker (for development)
```sh
cd backend && AUBOO_LIBRARY_DIR=/path/to/audiobooks AUBOO_DATA_DIR=/tmp/auboo go run ./cmd/auboo   # needs ffmpeg
cd frontend && npm install && npm run dev                                                       # http://localhost:5173
```

See [`docs/ROADMAP.md`](docs/ROADMAP.md) for what comes next.

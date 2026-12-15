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
- `CONTEXT.md` and `docs/adr/`: domain glossary and decisions

## Run it
Put your Library Folders in one folder (each top-level folder becomes a Library, such as `Fiction/` and `Kids/`), then:

```sh
AUBOO_LIBRARY=/path/to/audiobooks docker compose up -d
```

The Web Player is at `http://<host>:8080` (change with `AUBOO_PORT`). Images are built for amd64, arm64 and armv7, so the same file works on a NAS, a Raspberry Pi or a home server.

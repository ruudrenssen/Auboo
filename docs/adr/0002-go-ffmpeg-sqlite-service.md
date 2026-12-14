---
status: accepted
---
# Service in Go, with ffmpeg for audio and SQLite for the Library index

The service must run in Docker on a NAS, a Raspberry Pi or a home server, so it has to be small, multi-arch (amd64, arm64, armv7) and light on memory. Go builds a single static binary with a small image and its HTTP server handles range requests, which seeking needs. ffmpeg/ffprobe read metadata, Chapters and Covers from any format and transcode what browsers can't play. SQLite keeps the Library index in one file next to the service, so no database container is needed.

## Considered Options

- **Node.js (Fastify)**: fine, but a larger image and runtime on a Pi, and no gain over Go here.
- **Python (FastAPI)**: quick to write, but heavier at runtime and weaker at streaming many files on small hardware.

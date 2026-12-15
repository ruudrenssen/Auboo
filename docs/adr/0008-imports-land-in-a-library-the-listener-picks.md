---
status: accepted
---
# A Playlist Import lands in a Library the Listener picks

The Import page asks which Library the playlist goes into, offering only the Libraries the Listener has Library Access to. The playlist becomes one Audiobook folder inside that Library Folder, named after the playlist, with each video saved as one Track whose file name starts with its playlist position (`007 - Title.m4a`), so the Scan keeps playlist order and each Track becomes one Chapter. Audio is kept in the format YouTube serves; the service already transcodes for Players that need it. If the folder already exists, a number is added (`Playlist (2)`) rather than mixing two imports.

This means metube needs write access to the whole audiobook folder. The service itself still mounts it read-only, so only metube can change files there.

## Considered Options

- **One fixed Import Library** (such as `YouTube/`): only that folder is writable and nothing else in the library can be touched, but every import ends up in one place, even a children's story next to a lecture series.
- **A fixed default that the Admin can extend**: flexible, but adds a setting per Library for little gain over choosing at import time.

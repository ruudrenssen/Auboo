# Auboo Web Player

The browser Player for Auboo: a SvelteKit app built as static files and served by Caddy, which also forwards `/api` to the service.

```sh
npm install
npm run dev     # http://localhost:5173, proxies /api to http://localhost:8080 (override with AUBOO_API_URL)
npm run check   # type-check
npm test        # unit tests (Vitest)
npm run build   # static output in build/
```

## What's in it
- `/library/{id}`: Cover grid with search, Series filter, Library tabs and a rescan button
- `/book/{id}`: details, Chapters (tap to play from one), resume or start over, download the whole Audiobook or single files
- Player bar on every page: plays across Tracks, seeks over the whole Audiobook, skips 15/30 s, jumps between Chapters, changes speed, and works with lock-screen and headset controls (Media Session)
- Tracks a browser can't play (such as WMA) are streamed as AAC from the service
- The position of each Audiobook is remembered on this device (`localStorage`) until accounts arrive

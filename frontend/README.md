# Auboo Web Player

The browser Player for Auboo: a SvelteKit app built as static files and served by Caddy, which also forwards `/api` to the service.

```sh
npm install
npm run dev     # http://localhost:5173, proxies /api to http://localhost:8080 (override with AUBOO_API_URL)
npm run check   # type-check
npm run build   # static output in build/
```

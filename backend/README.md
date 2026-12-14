# Auboo service

The back end: a Go HTTP service that serves the REST API in [`../docs/api/openapi.yaml`](../docs/api/openapi.yaml).

```sh
go test ./...
AUBOO_LIBRARY_DIR=/path/to/audiobooks AUBOO_DATA_DIR=/tmp/auboo go run ./cmd/auboo
curl localhost:8080/api/v1/health
```

| Variable | Default | Meaning |
|---|---|---|
| `AUBOO_LISTEN` | `:8080` | Address to listen on |
| `AUBOO_LIBRARY_DIR` | `/library` | Folder holding the Library Folders (read-only) |
| `AUBOO_DATA_DIR` | `/data` | Writable folder for the Library index and caches |

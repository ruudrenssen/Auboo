package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestCreateImportKeepsKind(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "auboo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	l, err := s.CreateListener(ctx, "Rudy", "x", true)
	if err != nil {
		t.Fatal(err)
	}
	imp, err := s.CreateImport(ctx, l.ID, "lib", ImportVideo, "https://www.youtube.com/watch?v=dQw4w9WgXcQ", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Import(ctx, imp.ID)
	if err != nil || got.Kind != ImportVideo {
		t.Fatalf("Import = %+v, %v; want kind video", got, err)
	}
}

// Imports made before single videos could be imported are playlists.
func TestOldImportsTableGetsKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auboo.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`CREATE TABLE imports (id TEXT PRIMARY KEY, listener_id TEXT NOT NULL, library_id TEXT NOT NULL,
		url TEXT NOT NULL, title TEXT NOT NULL DEFAULT '', folder TEXT NOT NULL DEFAULT '', status TEXT NOT NULL,
		total INTEGER NOT NULL DEFAULT 0, done INTEGER NOT NULL DEFAULT 0, failed INTEGER NOT NULL DEFAULT 0,
		error TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, finished_at TEXT);
		INSERT INTO imports(id, listener_id, library_id, url, status, created_at)
		VALUES ('i', 'k', 'lib', 'https://www.youtube.com/playlist?list=PLx', 'done', '2026-12-15T00:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got, err := s.Import(context.Background(), "i")
	if err != nil || got.Kind != ImportPlaylist {
		t.Fatalf("Import = %+v, %v; want kind playlist", got, err)
	}
}

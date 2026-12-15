package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// A database made before Library Access gets the new column, and its
// Listeners start without access.
func TestMigrateListenersFromStep1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auboo.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`CREATE TABLE listeners (id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE COLLATE NOCASE,
		password_hash TEXT NOT NULL, is_admin INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL);
		INSERT INTO listeners VALUES ('k', 'Kid', 'x', 0, '2026-12-15T00:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	old.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	kid, err := s.Listener(ctx, "k")
	if err != nil {
		t.Fatal(err)
	}
	if kid.AllLibraries {
		t.Fatal("migrated Listener sees all Libraries")
	}
	if kid.IsImporter() {
		t.Fatal("migrated Listener is an Importer")
	}
	if ok, _ := s.CanSeeLibrary(ctx, kid, "lib"); ok {
		t.Fatal("migrated Listener sees a Library")
	}
	if err := s.SetLibraryAccess(ctx, "k", false, []string{"lib"}); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.CanSeeLibrary(ctx, kid, "lib"); !ok {
		t.Fatal("grant not applied")
	}
	// Opening again is a no-op.
	s.Close()
	if s, err = Open(path); err != nil {
		t.Fatal(err)
	}
}

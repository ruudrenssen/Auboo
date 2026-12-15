package store

import (
	"context"
	"time"
)

// Unlisted Libraries: Library Folders an Admin removed from Auboo (ADR 0011).
// The folder and its books stay on disk; the Scan skips the folder until an
// Admin adds the Library back. Keyed by folder name, which the Library id
// derives from, so adding it back gives the same id and Library Access.
const unlistedSchema = `
CREATE TABLE IF NOT EXISTS unlisted_libraries (
	name TEXT PRIMARY KEY,
	unlisted_at TEXT NOT NULL
);
`

// UnlistedLibraries returns the folder names of unlisted Libraries.
func (s *Store) UnlistedLibraries(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM unlisted_libraries ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[n] = true
	}
	return out, rows.Err()
}

// UnlistLibrary marks a Library Folder as unlisted.
func (s *Store) UnlistLibrary(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO unlisted_libraries(name, unlisted_at) VALUES(?,?)`,
		name, time.Now().UTC().Format(time.RFC3339))
	return err
}

// RelistLibrary lists an unlisted Library Folder again.
func (s *Store) RelistLibrary(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM unlisted_libraries WHERE name=?`, name)
	return err
}

// AddLibrary records a Library before its first Scan, so it is listed at once.
// It leaves a Library that is already known as it is.
func (s *Store) AddLibrary(ctx context.Context, id, name string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO libraries(id,name,last_scan_at) VALUES(?,?,NULL)`, id, name)
	return err
}

package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

const importSchema = `
CREATE TABLE IF NOT EXISTS imports (
	id TEXT PRIMARY KEY,
	listener_id TEXT NOT NULL REFERENCES listeners(id) ON DELETE CASCADE,
	library_id TEXT NOT NULL,
	url TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	folder TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	total INTEGER NOT NULL DEFAULT 0,
	done INTEGER NOT NULL DEFAULT 0,
	failed INTEGER NOT NULL DEFAULT 0,
	error TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	finished_at TEXT
);
CREATE INDEX IF NOT EXISTS imports_listener ON imports(listener_id, created_at);
CREATE TABLE IF NOT EXISTS import_dismissals (
	listener_id TEXT NOT NULL REFERENCES listeners(id) ON DELETE CASCADE,
	import_id TEXT NOT NULL REFERENCES imports(id) ON DELETE CASCADE,
	PRIMARY KEY (listener_id, import_id)
);
`

// Import kinds: one video, or a whole playlist.
const (
	ImportVideo    = "video"
	ImportPlaylist = "playlist"
)

// migrateImports adds the kind column that came with single-video imports;
// Imports from before are playlists.
func migrateImports(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('imports') WHERE name='kind'`).Scan(&n); err != nil || n > 0 {
		return err
	}
	_, err := db.Exec(`ALTER TABLE imports ADD COLUMN kind TEXT NOT NULL DEFAULT 'playlist'`)
	return err
}

// Import states, in the order an Import goes through them.
const (
	// ImportStarting: reading the playlist and handing it to metube.
	ImportStarting = "starting"
	// ImportDownloading: metube is downloading the Tracks.
	ImportDownloading = "downloading"
	// ImportDone: every Track metube could get is there and the Library was scanned.
	ImportDone = "done"
	// ImportFailed: nothing could be imported; Error says why.
	ImportFailed = "failed"
)

// Import is one YouTube Import (ADR 0008): a video or a playlist.
type Import struct {
	ID string
	// Kind is ImportVideo or ImportPlaylist.
	Kind         string
	ListenerID   string
	ListenerName string // filled in by Imports
	LibraryID    string
	URL          string
	// Title is the video's or playlist's title, once known.
	Title string
	// Folder is the Audiobook folder inside the Library Folder, once chosen.
	Folder string
	Status string
	// Total, Done and Failed count Tracks.
	Total, Done, Failed int
	Error               string
	CreatedAt           time.Time
	FinishedAt          *time.Time
}

// Active reports whether the Import is still running.
func (i Import) Active() bool { return i.Status == ImportStarting || i.Status == ImportDownloading }

// CreateImport stores a new Import in the starting state.
func (s *Store) CreateImport(ctx context.Context, listenerID, libraryID, kind, url string, now time.Time) (Import, error) {
	i := Import{ID: uuid.NewString(), Kind: kind, ListenerID: listenerID, LibraryID: libraryID, URL: url,
		Status: ImportStarting, CreatedAt: now.UTC().Truncate(time.Second)}
	_, err := s.db.ExecContext(ctx, `INSERT INTO imports(id, kind, listener_id, library_id, url, status, created_at) VALUES(?,?,?,?,?,?,?)`,
		i.ID, i.Kind, i.ListenerID, i.LibraryID, i.URL, i.Status, ts(i.CreatedAt))
	return i, err
}

// SaveImport stores an Import's progress.
func (s *Store) SaveImport(ctx context.Context, i Import) error {
	var finished any
	if i.FinishedAt != nil {
		finished = ts(*i.FinishedAt)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE imports SET title=?, folder=?, status=?, total=?, done=?, failed=?, error=?, finished_at=? WHERE id=?`,
		i.Title, i.Folder, i.Status, i.Total, i.Done, i.Failed, i.Error, finished, i.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

const importCols = `i.id, i.kind, i.listener_id, COALESCE(l.name, ''), i.library_id, i.url, i.title, i.folder, i.status,
	i.total, i.done, i.failed, i.error, i.created_at, i.finished_at`

func scanImport(row interface{ Scan(...any) error }) (Import, error) {
	var i Import
	var created string
	var finished sql.NullString
	err := row.Scan(&i.ID, &i.Kind, &i.ListenerID, &i.ListenerName, &i.LibraryID, &i.URL, &i.Title, &i.Folder, &i.Status,
		&i.Total, &i.Done, &i.Failed, &i.Error, &created, &finished)
	if errors.Is(err, sql.ErrNoRows) {
		return i, ErrNotFound
	}
	if err != nil {
		return i, err
	}
	i.CreatedAt, _ = time.Parse(time.RFC3339, created)
	if finished.Valid {
		t, _ := time.Parse(time.RFC3339, finished.String)
		i.FinishedAt = &t
	}
	return i, nil
}

func (s *Store) queryImports(ctx context.Context, where string, args ...any) ([]Import, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+importCols+` FROM imports i LEFT JOIN listeners l ON l.id = i.listener_id `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Import
	for rows.Next() {
		i, err := scanImport(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// Imports lists the latest Imports, newest first: one Listener's, or
// everyone's when listenerID is empty. Imports that viewer has dismissed are
// left out.
func (s *Store) Imports(ctx context.Context, viewer, listenerID string, limit int) ([]Import, error) {
	const notDismissed = `NOT EXISTS (SELECT 1 FROM import_dismissals d WHERE d.import_id = i.id AND d.listener_id = ?)`
	if listenerID == "" {
		return s.queryImports(ctx, `WHERE `+notDismissed+` ORDER BY i.created_at DESC, i.rowid DESC LIMIT ?`, viewer, limit)
	}
	return s.queryImports(ctx, `WHERE i.listener_id=? AND `+notDismissed+` ORDER BY i.created_at DESC, i.rowid DESC LIMIT ?`,
		listenerID, viewer, limit)
}

// DismissImport hides an Import from viewer's list of Imports. Others who can
// see it still do.
func (s *Store) DismissImport(ctx context.Context, viewer, importID string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO import_dismissals(listener_id, import_id) VALUES(?, ?)`, viewer, importID)
	return err
}

// ActiveImports lists the Imports that are still starting or downloading, oldest first.
func (s *Store) ActiveImports(ctx context.Context) ([]Import, error) {
	return s.queryImports(ctx, `WHERE i.status IN (?, ?) ORDER BY i.created_at, i.rowid`, ImportStarting, ImportDownloading)
}

// Import returns one Import.
func (s *Store) Import(ctx context.Context, id string) (Import, error) {
	return scanImport(s.db.QueryRowContext(ctx, `SELECT `+importCols+` FROM imports i LEFT JOIN listeners l ON l.id = i.listener_id WHERE i.id=?`, id))
}

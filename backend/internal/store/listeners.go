package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ErrNameTaken is returned when another Listener already has the name.
var ErrNameTaken = errors.New("name taken")

// ErrSetupDone is returned when Setup runs while a Listener already exists.
var ErrSetupDone = errors.New("setup already done")

const listenerSchema = `
CREATE TABLE IF NOT EXISTS listeners (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	password_hash TEXT NOT NULL,
	is_admin INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	all_libraries INTEGER NOT NULL DEFAULT 0,
	may_import INTEGER NOT NULL DEFAULT 0
);
-- Library Access: which Libraries a Listener may see. No foreign key to
-- libraries, so a grant survives a Library Folder that is briefly missing.
CREATE TABLE IF NOT EXISTS library_access (
	listener_id TEXT NOT NULL REFERENCES listeners(id) ON DELETE CASCADE,
	library_id TEXT NOT NULL,
	PRIMARY KEY (listener_id, library_id)
);
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	listener_id TEXT NOT NULL REFERENCES listeners(id) ON DELETE CASCADE,
	user_agent TEXT NOT NULL,
	created_at TEXT NOT NULL,
	last_used_at TEXT NOT NULL,
	expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_listener ON sessions(listener_id);
`

// Listener is a person with an account on the service.
type Listener struct {
	ID           string
	Name         string
	PasswordHash string
	Admin        bool
	CreatedAt    time.Time
	// AllLibraries gives Library Access to every Library, including new ones.
	AllLibraries bool
	// MayImport makes the Listener an Importer (ADR 0010); Admins always are.
	MayImport bool
}

// SeesEveryLibrary reports whether the Listener needs no per-Library grant.
func (l Listener) SeesEveryLibrary() bool { return l.Admin || l.AllLibraries }

// IsImporter reports whether the Listener may do Playlist Imports (ADR 0010).
func (l Listener) IsImporter() bool { return l.Admin || l.MayImport }

// Session is a signed-in Web Player (ADR 0006). Only the hash of its token is kept.
type Session struct {
	TokenHash  string
	ListenerID string
	UserAgent  string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
}

const listenerCols = `id, name, password_hash, is_admin, created_at, all_libraries, may_import`

func scanListener(row interface{ Scan(...any) error }) (Listener, error) {
	var l Listener
	var created string
	if err := row.Scan(&l.ID, &l.Name, &l.PasswordHash, &l.Admin, &created, &l.AllLibraries, &l.MayImport); errors.Is(err, sql.ErrNoRows) {
		return l, ErrNotFound
	} else if err != nil {
		return l, err
	}
	l.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return l, nil
}

// ListenerCount returns how many Listeners exist; 0 means Setup is still open.
func (s *Store) ListenerCount(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM listeners`).Scan(&n)
	return n, err
}

// CreateFirstAdmin creates the first Listener as Admin, only while none exist (ADR 0005).
func (s *Store) CreateFirstAdmin(ctx context.Context, name, passwordHash string) (Listener, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Listener{}, err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM listeners`).Scan(&n); err != nil {
		return Listener{}, err
	}
	if n > 0 {
		return Listener{}, ErrSetupDone
	}
	l, err := insertListener(ctx, tx, name, passwordHash, true)
	if err != nil {
		return l, err
	}
	return l, tx.Commit()
}

// CreateListener adds a Listener.
func (s *Store) CreateListener(ctx context.Context, name, passwordHash string, admin bool) (Listener, error) {
	return insertListener(ctx, s.db, name, passwordHash, admin)
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func insertListener(ctx context.Context, db execer, name, passwordHash string, admin bool) (Listener, error) {
	l := Listener{ID: uuid.NewString(), Name: name, PasswordHash: passwordHash, Admin: admin, CreatedAt: time.Now().UTC().Truncate(time.Second)}
	_, err := db.ExecContext(ctx, `INSERT INTO listeners(`+listenerCols+`) VALUES(?,?,?,?,?,?,?)`,
		l.ID, l.Name, l.PasswordHash, l.Admin, l.CreatedAt.Format(time.RFC3339), l.AllLibraries, l.MayImport)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return Listener{}, ErrNameTaken
	}
	return l, err
}

// Listeners lists every Listener by name.
func (s *Store) Listeners(ctx context.Context) ([]Listener, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+listenerCols+` FROM listeners ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Listener
	for rows.Next() {
		l, err := scanListener(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Listener returns one Listener by id.
func (s *Store) Listener(ctx context.Context, id string) (Listener, error) {
	return scanListener(s.db.QueryRowContext(ctx, `SELECT `+listenerCols+` FROM listeners WHERE id=?`, id))
}

// ListenerByName returns one Listener by name, ignoring case.
func (s *Store) ListenerByName(ctx context.Context, name string) (Listener, error) {
	return scanListener(s.db.QueryRowContext(ctx, `SELECT `+listenerCols+` FROM listeners WHERE name=?`, name))
}

// SetPassword replaces a Listener's password hash and ends their Sessions,
// except the one with keepTokenHash (empty ends them all).
func (s *Store) SetPassword(ctx context.Context, listenerID, passwordHash, keepTokenHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE listeners SET password_hash=? WHERE id=?`, passwordHash, listenerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE listener_id=? AND token_hash<>?`, listenerID, keepTokenHash); err != nil {
		return err
	}
	return tx.Commit()
}

// ErrLastAdmin is returned when a change would leave the service without an Admin.
var ErrLastAdmin = errors.New("last admin")

// DeleteListener removes a Listener and their Sessions. The last Admin can't be removed.
func (s *Store) DeleteListener(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	l, err := scanListener(tx.QueryRowContext(ctx, `SELECT `+listenerCols+` FROM listeners WHERE id=?`, id))
	if err != nil {
		return err
	}
	if l.Admin {
		var admins int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM listeners WHERE is_admin=1`).Scan(&admins); err != nil {
			return err
		}
		if admins <= 1 {
			return ErrLastAdmin
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM listeners WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateSession stores a new Session.
func (s *Store) CreateSession(ctx context.Context, sess Session) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions(token_hash,listener_id,user_agent,created_at,last_used_at,expires_at)
		VALUES(?,?,?,?,?,?)`, sess.TokenHash, sess.ListenerID, sess.UserAgent,
		ts(sess.CreatedAt), ts(sess.LastUsedAt), ts(sess.ExpiresAt))
	return err
}

// SessionListener returns a Session that has not expired at now, with its Listener.
func (s *Store) SessionListener(ctx context.Context, tokenHash string, now time.Time) (Session, Listener, error) {
	row := s.db.QueryRowContext(ctx, `SELECT s.token_hash, s.listener_id, s.user_agent, s.created_at, s.last_used_at, s.expires_at,
		l.id, l.name, l.password_hash, l.is_admin, l.created_at, l.all_libraries, l.may_import
		FROM sessions s JOIN listeners l ON l.id = s.listener_id WHERE s.token_hash=? AND s.expires_at > ?`, tokenHash, ts(now))
	var sess Session
	var l Listener
	var created, lastUsed, expires, lCreated string
	err := row.Scan(&sess.TokenHash, &sess.ListenerID, &sess.UserAgent, &created, &lastUsed, &expires,
		&l.ID, &l.Name, &l.PasswordHash, &l.Admin, &lCreated, &l.AllLibraries, &l.MayImport)
	if errors.Is(err, sql.ErrNoRows) {
		return sess, l, ErrNotFound
	}
	if err != nil {
		return sess, l, err
	}
	sess.CreatedAt, _ = time.Parse(time.RFC3339, created)
	sess.LastUsedAt, _ = time.Parse(time.RFC3339, lastUsed)
	sess.ExpiresAt, _ = time.Parse(time.RFC3339, expires)
	l.CreatedAt, _ = time.Parse(time.RFC3339, lCreated)
	return sess, l, nil
}

// TouchSession records use of a Session and moves its expiry.
func (s *Store) TouchSession(ctx context.Context, tokenHash string, lastUsed, expires time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET last_used_at=?, expires_at=? WHERE token_hash=?`, ts(lastUsed), ts(expires), tokenHash)
	return err
}

// DeleteSession ends one Session.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash=?`, tokenHash)
	return err
}

// DeleteExpiredSessions removes Sessions that expired before now.
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, ts(now))
	return err
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// migrateListeners adds the columns that came after the first Listeners table:
// all_libraries (Library Access) and may_import (Importers, ADR 0010).
func migrateListeners(db *sql.DB) error {
	for _, col := range []string{"all_libraries", "may_import"} {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('listeners') WHERE name=?`, col).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if _, err := db.Exec(`ALTER TABLE listeners ADD COLUMN ` + col + ` INTEGER NOT NULL DEFAULT 0`); err != nil {
				return err
			}
		}
	}
	return nil
}

// SetMayImport makes a Listener an Importer or not (ADR 0010).
func (s *Store) SetMayImport(ctx context.Context, listenerID string, may bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE listeners SET may_import=? WHERE id=?`, may, listenerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// LibraryAccess returns the ids of the Libraries a Listener was given, for
// every Listener, keyed by Listener id.
func (s *Store) LibraryAccess(ctx context.Context) (map[string][]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT listener_id, library_id FROM library_access ORDER BY library_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var l, lib string
		if err := rows.Scan(&l, &lib); err != nil {
			return nil, err
		}
		out[l] = append(out[l], lib)
	}
	return out, rows.Err()
}

// SetLibraryAccess replaces a Listener's Library Access.
func (s *Store) SetLibraryAccess(ctx context.Context, listenerID string, all bool, libraryIDs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE listeners SET all_libraries=? WHERE id=?`, all, listenerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_access WHERE listener_id=?`, listenerID); err != nil {
		return err
	}
	for _, id := range libraryIDs {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO library_access(listener_id, library_id) VALUES(?,?)`, listenerID, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CanSeeLibrary reports whether a Listener has Library Access to a Library.
func (s *Store) CanSeeLibrary(ctx context.Context, l Listener, libraryID string) (bool, error) {
	if l.SeesEveryLibrary() {
		return true, nil
	}
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM library_access WHERE listener_id=? AND library_id=?`, l.ID, libraryID).Scan(&n)
	return n > 0, err
}

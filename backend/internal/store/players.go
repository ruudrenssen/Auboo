package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrTooManyPairings is returned when too many Pairing requests are waiting.
var ErrTooManyPairings = errors.New("too many pairing requests")

// maxPendingPairings caps waiting requests, so nobody can fill the database.
const maxPendingPairings = 100

const playerSchema = `
CREATE TABLE IF NOT EXISTS pairing_requests (
	id TEXT PRIMARY KEY,
	device_code_hash TEXT NOT NULL UNIQUE,
	user_code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	kind TEXT NOT NULL,
	has_screen INTEGER NOT NULL,
	created_at TEXT NOT NULL,
	expires_at TEXT NOT NULL,
	last_poll_at TEXT,
	listener_id TEXT REFERENCES listeners(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS players (
	id TEXT PRIMARY KEY,
	listener_id TEXT NOT NULL REFERENCES listeners(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	kind TEXT NOT NULL,
	token_hash TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL,
	last_used_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS players_listener ON players(listener_id);
`

// PairingRequest is an App or Device waiting to be Paired (ADR 0003, ADR 0007).
// Only the hash of its device code is kept.
type PairingRequest struct {
	ID             string
	DeviceCodeHash string
	UserCode       string
	Name           string
	Kind           string // "app" or "device"
	HasScreen      bool
	CreatedAt      time.Time
	ExpiresAt      time.Time
	LastPollAt     time.Time
	// ListenerID is set once a Listener confirmed the request.
	ListenerID string
}

// Player is a Paired Player: an App or Device with its own token.
type Player struct {
	ID         string
	ListenerID string
	Name       string
	Kind       string
	TokenHash  string
	CreatedAt  time.Time
	LastUsedAt time.Time
}

const pairingCols = `id, device_code_hash, user_code, name, kind, has_screen, created_at, expires_at, last_poll_at, listener_id`

func scanPairing(row interface{ Scan(...any) error }) (PairingRequest, error) {
	var p PairingRequest
	var created, expires string
	var lastPoll, listener sql.NullString
	err := row.Scan(&p.ID, &p.DeviceCodeHash, &p.UserCode, &p.Name, &p.Kind, &p.HasScreen, &created, &expires, &lastPoll, &listener)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339, created)
	p.ExpiresAt, _ = time.Parse(time.RFC3339, expires)
	p.LastPollAt, _ = time.Parse(time.RFC3339, lastPoll.String)
	p.ListenerID = listener.String
	return p, nil
}

// CreatePairing stores a new Pairing request.
func (s *Store) CreatePairing(ctx context.Context, p PairingRequest, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM pairing_requests WHERE expires_at > ?`, ts(now)).Scan(&n); err != nil {
		return err
	}
	if n >= maxPendingPairings {
		return ErrTooManyPairings
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pairing_requests(`+pairingCols+`) VALUES(?,?,?,?,?,?,?,?,NULL,NULL)`,
		p.ID, p.DeviceCodeHash, p.UserCode, p.Name, p.Kind, p.HasScreen, ts(p.CreatedAt), ts(p.ExpiresAt)); err != nil {
		return err
	}
	return tx.Commit()
}

// PairingByDeviceCode finds an unexpired request by the hash of its device code.
func (s *Store) PairingByDeviceCode(ctx context.Context, hash string, now time.Time) (PairingRequest, error) {
	return scanPairing(s.db.QueryRowContext(ctx, `SELECT `+pairingCols+` FROM pairing_requests
		WHERE device_code_hash=? AND expires_at > ?`, hash, ts(now)))
}

// PairingByUserCode finds an unexpired, unconfirmed request by its Pairing Code.
func (s *Store) PairingByUserCode(ctx context.Context, code string, now time.Time) (PairingRequest, error) {
	return scanPairing(s.db.QueryRowContext(ctx, `SELECT `+pairingCols+` FROM pairing_requests
		WHERE user_code=? AND expires_at > ? AND listener_id IS NULL`, code, ts(now)))
}

// WaitingPairings lists unconfirmed requests from Devices without a screen
// made after since: the Players waiting nearby (ADR 0007).
func (s *Store) WaitingPairings(ctx context.Context, since, now time.Time) ([]PairingRequest, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+pairingCols+` FROM pairing_requests
		WHERE has_screen=0 AND listener_id IS NULL AND created_at > ? AND expires_at > ? ORDER BY created_at DESC`, ts(since), ts(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PairingRequest
	for rows.Next() {
		p, err := scanPairing(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ConfirmPairing records that a Listener confirmed a waiting request.
// The second result is false if the request was gone or confirmed already.
func (s *Store) ConfirmPairing(ctx context.Context, id, listenerID, name string, now time.Time) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE pairing_requests SET listener_id=?, name=?
		WHERE id=? AND listener_id IS NULL AND expires_at > ?`, listenerID, name, id, ts(now))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// TouchPairingPoll records when a Player last asked about its request.
func (s *Store) TouchPairingPoll(ctx context.Context, id string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE pairing_requests SET last_poll_at=? WHERE id=?`, ts(at), id)
	return err
}

// CompletePairing turns a confirmed request into a Paired Player.
func (s *Store) CompletePairing(ctx context.Context, requestID string, p Player) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM pairing_requests WHERE id=? AND listener_id=?`, requestID, p.ListenerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO players(id, listener_id, name, kind, token_hash, created_at, last_used_at)
		VALUES(?,?,?,?,?,?,?)`, p.ID, p.ListenerID, p.Name, p.Kind, p.TokenHash, ts(p.CreatedAt), ts(p.LastUsedAt)); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteExpiredPairings removes requests that expired before now.
func (s *Store) DeleteExpiredPairings(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pairing_requests WHERE expires_at <= ?`, ts(now))
	return err
}

// NewPlayerID returns an id for a new Paired Player.
func NewPlayerID() string { return uuid.NewString() }

const playerCols = `id, listener_id, name, kind, token_hash, created_at, last_used_at`

func scanPlayer(row interface{ Scan(...any) error }) (Player, error) {
	var p Player
	var created, used string
	err := row.Scan(&p.ID, &p.ListenerID, &p.Name, &p.Kind, &p.TokenHash, &created, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339, created)
	p.LastUsedAt, _ = time.Parse(time.RFC3339, used)
	return p, err
}

// PlayerListener returns a Paired Player by the hash of its token, with its Listener.
func (s *Store) PlayerListener(ctx context.Context, tokenHash string) (Player, Listener, error) {
	p, err := scanPlayer(s.db.QueryRowContext(ctx, `SELECT `+playerCols+` FROM players WHERE token_hash=?`, tokenHash))
	if err != nil {
		return p, Listener{}, err
	}
	l, err := s.Listener(ctx, p.ListenerID)
	return p, l, err
}

// TouchPlayer records when a Paired Player was last used.
func (s *Store) TouchPlayer(ctx context.Context, id string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE players SET last_used_at=? WHERE id=?`, ts(at), id)
	return err
}

// Players lists a Listener's Paired Players, most recently used first.
func (s *Store) Players(ctx context.Context, listenerID string) ([]Player, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+playerCols+` FROM players WHERE listener_id=? ORDER BY last_used_at DESC`, listenerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Player
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RenamePlayer renames one of a Listener's Paired Players.
func (s *Store) RenamePlayer(ctx context.Context, listenerID, id, name string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE players SET name=? WHERE id=? AND listener_id=?`, name, id, listenerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeletePlayer Unpairs one of a Listener's Paired Players.
func (s *Store) DeletePlayer(ctx context.Context, listenerID, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM players WHERE id=? AND listener_id=?`, id, listenerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SessionID is the public id of a Session: the start of its token hash, which
// can't be turned back into the token.
func SessionID(tokenHash string) string {
	if len(tokenHash) < 16 {
		return tokenHash
	}
	return tokenHash[:16]
}

// Sessions lists a Listener's unexpired Sessions, most recently used first.
func (s *Store) Sessions(ctx context.Context, listenerID string, now time.Time) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT token_hash, listener_id, user_agent, created_at, last_used_at, expires_at
		FROM sessions WHERE listener_id=? AND expires_at > ? ORDER BY last_used_at DESC`, listenerID, ts(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var sess Session
		var created, used, expires string
		if err := rows.Scan(&sess.TokenHash, &sess.ListenerID, &sess.UserAgent, &created, &used, &expires); err != nil {
			return nil, err
		}
		sess.CreatedAt, _ = time.Parse(time.RFC3339, created)
		sess.LastUsedAt, _ = time.Parse(time.RFC3339, used)
		sess.ExpiresAt, _ = time.Parse(time.RFC3339, expires)
		out = append(out, sess)
	}
	return out, rows.Err()
}

// DeleteSessionByID signs out one of a Listener's Sessions by its SessionID.
func (s *Store) DeleteSessionByID(ctx context.Context, listenerID, id string) error {
	if len(id) != 16 {
		return ErrNotFound
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE listener_id=? AND substr(token_hash, 1, 16)=?`, listenerID, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

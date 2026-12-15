package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const progressSchema = `
-- Where each Listener is in each Audiobook. No foreign key to audiobooks: a
-- Scan replaces their rows, and the position should outlive that.
CREATE TABLE IF NOT EXISTS progress (
	listener_id TEXT NOT NULL REFERENCES listeners(id) ON DELETE CASCADE,
	audiobook_id TEXT NOT NULL,
	track INTEGER NOT NULL,
	position REAL NOT NULL,
	saved_at INTEGER NOT NULL,
	PRIMARY KEY (listener_id, audiobook_id)
);
CREATE INDEX IF NOT EXISTS progress_recent ON progress(listener_id, saved_at DESC);
`

// Progress is where a Listener is in an Audiobook.
type Progress struct {
	AudiobookID string
	Track       int
	Position    float64 // seconds into the Track
	SavedAt     time.Time
}

func scanProgress(row interface{ Scan(...any) error }) (Progress, error) {
	var p Progress
	var ms int64
	err := row.Scan(&p.AudiobookID, &p.Track, &p.Position, &ms)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	p.SavedAt = time.UnixMilli(ms).UTC()
	return p, err
}

// SaveProgress stores a position unless a later one is already stored, so the
// most recent save wins whichever Player sends last. It returns what is stored.
func (s *Store) SaveProgress(ctx context.Context, listenerID string, p Progress) (Progress, error) {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO progress(listener_id, audiobook_id, track, position, saved_at)
		VALUES(?,?,?,?,?)
		ON CONFLICT(listener_id, audiobook_id) DO UPDATE SET track=excluded.track, position=excluded.position, saved_at=excluded.saved_at
		WHERE excluded.saved_at >= progress.saved_at`,
		listenerID, p.AudiobookID, p.Track, p.Position, p.SavedAt.UnixMilli()); err != nil {
		return p, err
	}
	return s.Progress(ctx, listenerID, p.AudiobookID)
}

// Progress returns a Listener's position in one Audiobook.
func (s *Store) Progress(ctx context.Context, listenerID, audiobookID string) (Progress, error) {
	return scanProgress(s.db.QueryRowContext(ctx, `SELECT audiobook_id, track, position, saved_at FROM progress
		WHERE listener_id=? AND audiobook_id=?`, listenerID, audiobookID))
}

// RecentProgress lists a Listener's positions, most recently saved first.
func (s *Store) RecentProgress(ctx context.Context, listenerID string, limit int) ([]Progress, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT audiobook_id, track, position, saved_at FROM progress
		WHERE listener_id=? ORDER BY saved_at DESC LIMIT ?`, listenerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Progress
	for rows.Next() {
		p, err := scanProgress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

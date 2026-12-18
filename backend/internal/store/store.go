// Package store keeps the Library index in SQLite (ADR 0002).
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/probe"

	_ "modernc.org/sqlite" // pure-Go driver keeps the binary static
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// Store is the SQLite-backed Library index.
type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS probe_cache (
	path TEXT PRIMARY KEY, size INTEGER NOT NULL, mtime INTEGER NOT NULL, data TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS libraries (
	id TEXT PRIMARY KEY, name TEXT NOT NULL, last_scan_at TEXT
);
CREATE TABLE IF NOT EXISTS audiobooks (
	id TEXT PRIMARY KEY,
	library_id TEXT NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
	rel_path TEXT NOT NULL,
	title TEXT NOT NULL,
	authors TEXT NOT NULL,
	narrators TEXT NOT NULL,
	series_id TEXT,
	series_name TEXT,
	series_position REAL,
	description TEXT,
	year INTEGER,
	duration REAL NOT NULL,
	size INTEGER NOT NULL,
	cover_path TEXT,
	cover_embedded INTEGER NOT NULL DEFAULT 0,
	sort_key TEXT NOT NULL,
	search TEXT NOT NULL,
	detail TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS audiobooks_library ON audiobooks(library_id, sort_key);
CREATE INDEX IF NOT EXISTS audiobooks_series ON audiobooks(series_id);
`

// Open opens or creates the index at path.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite has one writer; one connection avoids lock errors
	if _, err := db.Exec(schema + listenerSchema + playerSchema + progressSchema + importSchema + unlistedSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}
	if err := migrateImports(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrateListeners(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// GetProbe implements library.ProbeCache.
func (s *Store) GetProbe(ctx context.Context, path string, size, mtime int64) (probe.Result, bool, error) {
	var data string
	err := s.db.QueryRowContext(ctx, `SELECT data FROM probe_cache WHERE path=? AND size=? AND mtime=?`, path, size, mtime).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return probe.Result{}, false, nil
	}
	if err != nil {
		return probe.Result{}, false, err
	}
	var r probe.Result
	if err := json.Unmarshal([]byte(data), &r); err != nil {
		return probe.Result{}, false, nil // treat a bad entry as a miss
	}
	return r, true, nil
}

// PutProbe implements library.ProbeCache.
func (s *Store) PutProbe(ctx context.Context, path string, size, mtime int64, r probe.Result) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO probe_cache(path,size,mtime,data) VALUES(?,?,?,?)
		ON CONFLICT(path) DO UPDATE SET size=excluded.size, mtime=excluded.mtime, data=excluded.data`, path, size, mtime, string(data))
	return err
}

// detail holds the parts of an Audiobook only needed for its detail page.
type detail struct {
	Tracks   []library.Track   `json:"tracks"`
	Chapters []library.Chapter `json:"chapters"`
}

// ReplaceLibrary implements library.Sink.
func (s *Store) ReplaceLibrary(ctx context.Context, lib library.Library, books []library.Audiobook, scannedAt time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO libraries(id,name,last_scan_at) VALUES(?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, last_scan_at=excluded.last_scan_at`,
		lib.ID, lib.Name, scannedAt.UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM audiobooks WHERE library_id=?`, lib.ID); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO audiobooks(id,library_id,rel_path,title,authors,narrators,
		series_id,series_name,series_position,description,year,duration,size,cover_path,cover_embedded,sort_key,search,detail)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, b := range books {
		authors, _ := json.Marshal(nonNil(b.Authors))
		narrators, _ := json.Marshal(nonNil(b.Narrators))
		det, _ := json.Marshal(detail{Tracks: b.Tracks, Chapters: b.Chapters})
		var coverPath *string
		embedded := false
		if b.Cover != nil {
			coverPath, embedded = &b.Cover.RelPath, b.Cover.Embedded
		}
		if _, err := stmt.ExecContext(ctx, b.ID, lib.ID, b.RelPath, b.Title, string(authors), string(narrators),
			nullStr(b.SeriesID), nullStr(b.SeriesName), b.SeriesPosition, nullStr(b.Description), b.Year,
			b.DurationSeconds, b.SizeBytes, coverPath, embedded, sortKey(b), searchText(b), string(det)); err != nil {
			return fmt.Errorf("insert %s: %w", b.RelPath, err)
		}
	}
	return tx.Commit()
}

// KeepLibraries implements library.Sink.
func (s *Store) KeepLibraries(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		_, err := s.db.ExecContext(ctx, `DELETE FROM libraries`)
		return err
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM libraries WHERE id NOT IN (?`+strings.Repeat(",?", len(ids)-1)+`)`, args...)
	return err
}

// LibraryRow is a Library with its counts.
type LibraryRow struct {
	ID             string
	Name           string
	AudiobookCount int
	LastScanAt     *time.Time
}

// Libraries lists all Libraries by name.
func (s *Store) Libraries(ctx context.Context) ([]LibraryRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.id, l.name, l.last_scan_at, COUNT(a.id)
		FROM libraries l LEFT JOIN audiobooks a ON a.library_id = l.id
		GROUP BY l.id ORDER BY l.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LibraryRow
	for rows.Next() {
		var r LibraryRow
		var last sql.NullString
		if err := rows.Scan(&r.ID, &r.Name, &last, &r.AudiobookCount); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, last.String); err == nil {
			r.LastScanAt = &t
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Query filters a list of Audiobooks.
type Query struct {
	Text     string
	SeriesID string
	Author   string
	Limit    int
	Offset   int
}

// Audiobooks lists one page of a Library's Audiobooks, without Tracks and
// Chapters. more is true when another page follows.
func (s *Store) Audiobooks(ctx context.Context, libraryID string, q Query) (books []library.Audiobook, more bool, err error) {
	where := []string{"library_id = ?"}
	args := []any{libraryID}
	if t := strings.TrimSpace(strings.ToLower(q.Text)); t != "" {
		for _, word := range strings.Fields(t) {
			where = append(where, "search LIKE ? ESCAPE '\\'")
			args = append(args, "%"+escapeLike(word)+"%")
		}
	}
	if q.SeriesID != "" {
		where = append(where, "series_id = ?")
		args = append(args, q.SeriesID)
	}
	if q.Author != "" {
		where = append(where, "EXISTS (SELECT 1 FROM json_each(authors) WHERE lower(value) = lower(?))")
		args = append(args, q.Author)
	}
	if q.Limit <= 0 {
		q.Limit = 50
	}
	args = append(args, q.Limit+1, q.Offset)
	rows, err := s.db.QueryContext(ctx, `SELECT `+summaryCols+` FROM audiobooks WHERE `+strings.Join(where, " AND ")+
		` ORDER BY sort_key LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		b, err := scanSummary(rows)
		if err != nil {
			return nil, false, err
		}
		books = append(books, b)
	}
	if len(books) > q.Limit {
		return books[:q.Limit], true, rows.Err()
	}
	return books, false, rows.Err()
}

// LibraryExists reports whether a Library id is known.
func (s *Store) LibraryExists(ctx context.Context, id string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM libraries WHERE id=?`, id).Scan(&n)
	return n > 0, err
}

// SeriesRow is a Series with its size.
type SeriesRow struct {
	ID             string
	Name           string
	AudiobookCount int
}

// Series lists the Series in a Library by name.
func (s *Store) Series(ctx context.Context, libraryID string) ([]SeriesRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT series_id, MIN(series_name), COUNT(*) FROM audiobooks
		WHERE library_id=? AND series_id IS NOT NULL GROUP BY series_id ORDER BY MIN(series_name) COLLATE NOCASE`, libraryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SeriesRow
	for rows.Next() {
		var r SeriesRow
		if err := rows.Scan(&r.ID, &r.Name, &r.AudiobookCount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Audiobook returns one Audiobook with its Tracks, Chapters and Cover.
func (s *Store) Audiobook(ctx context.Context, id string) (library.Audiobook, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+summaryCols+`, rel_path, description, year, cover_path, cover_embedded, detail
		FROM audiobooks WHERE id=?`, id)
	var b library.Audiobook
	var description, coverPath sql.NullString
	var year sql.NullInt64
	var embedded bool
	var det string
	var sum summary
	dest := append(sum.dest(&b), &b.RelPath, &description, &year, &coverPath, &embedded, &det)
	if err := row.Scan(dest...); errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	} else if err != nil {
		return b, err
	}
	if err := sum.decode(&b); err != nil {
		return b, err
	}
	b.Description = description.String
	if year.Valid {
		y := int(year.Int64)
		b.Year = &y
	}
	if coverPath.Valid {
		b.Cover = &library.Cover{RelPath: coverPath.String, Embedded: embedded}
	}
	var d detail
	if err := json.Unmarshal([]byte(det), &d); err != nil {
		return b, err
	}
	b.Tracks, b.Chapters = d.Tracks, d.Chapters
	return b, nil
}

// LibraryName returns the folder name of a Library.
func (s *Store) LibraryName(ctx context.Context, id string) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT name FROM libraries WHERE id=?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

const summaryCols = `id, library_id, title, authors, narrators, series_id, series_name, series_position, duration, size, cover_path IS NOT NULL`

// summary holds the summary columns before they are decoded.
type summary struct {
	authors, narrators   string
	seriesID, seriesName sql.NullString
	seriesPos            sql.NullFloat64
	hasCover             bool
}

func (s *summary) dest(b *library.Audiobook) []any {
	return []any{&b.ID, &b.LibraryID, &b.Title, &s.authors, &s.narrators, &s.seriesID, &s.seriesName, &s.seriesPos, &b.DurationSeconds, &b.SizeBytes, &s.hasCover}
}

func (s *summary) decode(b *library.Audiobook) error {
	if err := json.Unmarshal([]byte(s.authors), &b.Authors); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(s.narrators), &b.Narrators); err != nil {
		return err
	}
	b.SeriesID, b.SeriesName = s.seriesID.String, s.seriesName.String
	if s.seriesPos.Valid {
		p := s.seriesPos.Float64
		b.SeriesPosition = &p
	}
	if s.hasCover {
		b.Cover = &library.Cover{}
	}
	return nil
}

func scanSummary(rows *sql.Rows) (library.Audiobook, error) {
	var b library.Audiobook
	var s summary
	if err := rows.Scan(s.dest(&b)...); err != nil {
		return b, err
	}
	return b, s.decode(&b)
}

func sortKey(b library.Audiobook) string {
	pos := ""
	if b.SeriesPosition != nil {
		pos = fmt.Sprintf("%012.3f", *b.SeriesPosition)
	}
	group := b.Title
	if b.SeriesName != "" {
		group = b.SeriesName
	}
	return strings.ToLower(group) + "\x00" + pos + "\x00" + strings.ToLower(b.Title)
}

func searchText(b library.Audiobook) string {
	parts := append([]string{b.Title, b.SeriesName}, b.Authors...)
	parts = append(parts, b.Narrators...)
	return strings.ToLower(strings.Join(parts, " "))
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func nullStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Cursor helpers: a cursor is an opaque offset.

// EncodeCursor turns an offset into a cursor string.
func EncodeCursor(offset int) string { return strconv.Itoa(offset) }

// DecodeCursor turns a cursor string into an offset; bad cursors start at 0.
func DecodeCursor(c string) int {
	n, err := strconv.Atoi(c)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

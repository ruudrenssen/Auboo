package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// JSON shapes from docs/api/openapi.yaml.

type libraryJSON struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	AudiobookCount int        `json:"audiobookCount"`
	Scanning       bool       `json:"scanning"`
	LastScanAt     *time.Time `json:"lastScanAt"`
}

type seriesRefJSON struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Position *float64 `json:"position"`
}

type seriesJSON struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	AudiobookCount int    `json:"audiobookCount"`
}

type audiobookSummaryJSON struct {
	ID              string         `json:"id"`
	LibraryID       string         `json:"libraryId"`
	Title           string         `json:"title"`
	Authors         []string       `json:"authors"`
	Narrators       []string       `json:"narrators"`
	Series          *seriesRefJSON `json:"series"`
	DurationSeconds float64        `json:"durationSeconds"`
	HasCover        bool           `json:"hasCover"`
}

type trackJSON struct {
	Index           int     `json:"index"`
	FileName        string  `json:"fileName"`
	DiscFolder      *string `json:"discFolder"`
	DurationSeconds float64 `json:"durationSeconds"`
	SizeBytes       int64   `json:"sizeBytes"`
	MimeType        string  `json:"mimeType"`
	BrowserPlayable bool    `json:"browserPlayable"`
}

type chapterJSON struct {
	Index           int     `json:"index"`
	Title           string  `json:"title"`
	TrackIndex      int     `json:"trackIndex"`
	StartSeconds    float64 `json:"startSeconds"`
	DurationSeconds float64 `json:"durationSeconds"`
}

type audiobookJSON struct {
	audiobookSummaryJSON
	Description *string       `json:"description"`
	Year        *int          `json:"year"`
	SizeBytes   int64         `json:"sizeBytes"`
	Tracks      []trackJSON   `json:"tracks"`
	Chapters    []chapterJSON `json:"chapters"`
}

func summaryJSON(b library.Audiobook) audiobookSummaryJSON {
	j := audiobookSummaryJSON{
		ID: b.ID, LibraryID: b.LibraryID, Title: b.Title,
		Authors: orEmpty(b.Authors), Narrators: orEmpty(b.Narrators),
		DurationSeconds: b.DurationSeconds, HasCover: b.Cover != nil,
	}
	if b.SeriesID != "" {
		j.Series = &seriesRefJSON{ID: b.SeriesID, Name: b.SeriesName, Position: b.SeriesPosition}
	}
	return j
}

func (s *Server) listLibraries(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Libraries(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	c, _ := callerFrom(r.Context())
	out := make([]libraryJSON, 0, len(rows))
	for _, l := range rows {
		if ok, err := s.Store.CanSeeLibrary(r.Context(), c.Listener, l.ID); err != nil {
			s.internalError(w, err)
			return
		} else if !ok {
			continue
		}
		out = append(out, libraryJSON{ID: l.ID, Name: l.Name, AudiobookCount: l.AudiobookCount,
			Scanning: s.Scanner.IsScanning(l.ID), LastScanAt: l.LastScanAt})
	}
	writeJSON(w, http.StatusOK, map[string]any{"libraries": out})
}

// requireLibrary writes a 404 and returns false when the Library is unknown,
// or the caller has no Library Access to it, so it doesn't reveal that it exists.
func (s *Server) requireLibrary(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("libraryId")
	ok, err := s.Store.LibraryExists(r.Context(), id)
	if err == nil && ok {
		ok, err = s.canSee(r, id)
	}
	if err != nil {
		s.internalError(w, err)
		return "", false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "No such Library")
		return "", false
	}
	return id, true
}

func (s *Server) listAudiobooks(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireLibrary(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	limit, err := strconv.Atoi(q.Get("limit"))
	if q.Get("limit") == "" {
		limit = 50
	} else if err != nil || limit < 1 || limit > 200 {
		writeError(w, http.StatusBadRequest, "bad_request", "limit must be between 1 and 200")
		return
	}
	offset := store.DecodeCursor(q.Get("cursor"))
	books, more, err := s.Store.Audiobooks(r.Context(), id, store.Query{
		Text: q.Get("q"), SeriesID: q.Get("seriesId"), Author: q.Get("author"), Limit: limit, Offset: offset,
	})
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]audiobookSummaryJSON, 0, len(books))
	for _, b := range books {
		out = append(out, summaryJSON(b))
	}
	var next *string
	if more {
		c := store.EncodeCursor(offset + len(books))
		next = &c
	}
	writeJSON(w, http.StatusOK, map[string]any{"audiobooks": out, "nextCursor": next})
}

func (s *Server) listSeries(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireLibrary(w, r)
	if !ok {
		return
	}
	rows, err := s.Store.Series(r.Context(), id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]seriesJSON, 0, len(rows))
	for _, sr := range rows {
		out = append(out, seriesJSON{ID: sr.ID, Name: sr.Name, AudiobookCount: sr.AudiobookCount})
	}
	writeJSON(w, http.StatusOK, map[string]any{"series": out})
}

func (s *Server) startScan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("libraryId")
	known := false
	if libs, err := s.Scanner.Libraries(); err == nil {
		for _, l := range libs {
			known = known || l.ID == id
		}
	}
	if !known {
		writeError(w, http.StatusNotFound, "not_found", "No such Library")
		return
	}
	s.scanInBackground(id)
	w.WriteHeader(http.StatusAccepted)
}

// scanInBackground starts a Scan of one Library that outlives the request.
func (s *Server) scanInBackground(id string) {
	ctx := s.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		if err := s.Scanner.ScanLibrary(ctx, id); err != nil && ctx.Err() == nil {
			s.logger().Error("scan failed", "library", id, "err", err)
		}
	}()
}

func (s *Server) getAudiobook(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadAudiobook(w, r)
	if !ok {
		return
	}
	j := audiobookJSON{audiobookSummaryJSON: summaryJSON(b), Year: b.Year, SizeBytes: b.SizeBytes,
		Tracks: []trackJSON{}, Chapters: []chapterJSON{}}
	if b.Description != "" {
		j.Description = &b.Description
	}
	for _, t := range b.Tracks {
		tj := trackJSON{Index: t.Index, FileName: t.FileName, DurationSeconds: t.DurationSeconds,
			SizeBytes: t.SizeBytes, MimeType: t.MimeType, BrowserPlayable: t.BrowserPlayable}
		if t.DiscFolder != "" {
			d := t.DiscFolder
			tj.DiscFolder = &d
		}
		j.Tracks = append(j.Tracks, tj)
	}
	for _, c := range b.Chapters {
		j.Chapters = append(j.Chapters, chapterJSON(c))
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) getCover(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadAudiobook(w, r)
	if !ok {
		return
	}
	if b.Cover == nil {
		writeError(w, http.StatusNotFound, "not_found", "This Audiobook has no Cover")
		return
	}
	size := 0
	if v := r.URL.Query().Get("size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 32 || n > 2048 {
			writeError(w, http.StatusBadRequest, "bad_request", "size must be between 32 and 2048")
			return
		}
		size = n
	}
	src, err := s.libraryPath(r.Context(), b.LibraryID, b.Cover.RelPath)
	if err != nil {
		s.internalError(w, err)
		return
	}
	file, err := s.Covers.File(r.Context(), b.ID, src, b.Cover.Embedded, size)
	if err != nil {
		s.internalError(w, err)
		return
	}
	// private: a Cover is only for Listeners with Library Access.
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, file)
}

// canSee reports whether the caller has Library Access to a Library.
func (s *Server) canSee(r *http.Request, libraryID string) (bool, error) {
	c, _ := callerFrom(r.Context())
	return s.Store.CanSeeLibrary(r.Context(), c.Listener, libraryID)
}

// loadAudiobook finds the Audiobook named in the path. Without Library Access
// to its Library, it answers 404 as if the Audiobook didn't exist.
func (s *Server) loadAudiobook(w http.ResponseWriter, r *http.Request) (library.Audiobook, bool) {
	b, err := s.Store.Audiobook(r.Context(), r.PathValue("audiobookId"))
	if err == nil {
		var ok bool
		if ok, err = s.canSee(r, b.LibraryID); err == nil && !ok {
			err = store.ErrNotFound
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such Audiobook")
		return b, false
	}
	if err != nil {
		s.internalError(w, err)
		return b, false
	}
	return b, true
}

// libraryPath resolves a path stored in the index to a file under the Library
// Folder, refusing anything that would escape it.
func (s *Server) libraryPath(ctx context.Context, libraryID, rel string) (string, error) {
	name, err := s.Store.LibraryName(ctx, libraryID)
	if err != nil {
		return "", err
	}
	base := filepath.Join(s.Scanner.Root, name)
	p := filepath.Join(base, rel)
	if p != base && !strings.HasPrefix(p, base+string(filepath.Separator)) {
		return "", errors.New("path escapes the Library Folder")
	}
	return p, nil
}

func (s *Server) internalError(w http.ResponseWriter, err error) {
	s.logger().Error("request failed", "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "Something went wrong")
}

func (s *Server) logger() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

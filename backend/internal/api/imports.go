package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/importer"
	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// importJSON is a Playlist Import as the API shows it.
type importJSON struct {
	ID           string     `json:"id"`
	Kind         string     `json:"kind"`
	URL          string     `json:"url"`
	LibraryID    string     `json:"libraryId"`
	LibraryName  string     `json:"libraryName"`
	ListenerName string     `json:"listenerName"`
	Title        string     `json:"title"`
	Status       string     `json:"status"`
	Total        int        `json:"total"`
	Done         int        `json:"done"`
	Failed       int        `json:"failed"`
	Progress     float64    `json:"progress"`
	Error        string     `json:"error,omitempty"`
	AudiobookID  string     `json:"audiobookId,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	FinishedAt   *time.Time `json:"finishedAt"`
}

func (s *Server) toImportJSON(r *http.Request, i store.Import) importJSON {
	out := importJSON{ID: i.ID, Kind: i.Kind, URL: i.URL, LibraryID: i.LibraryID, ListenerName: i.ListenerName, Title: i.Title,
		Status: i.Status, Total: i.Total, Done: i.Done, Failed: i.Failed, Error: i.Error,
		CreatedAt: i.CreatedAt, FinishedAt: i.FinishedAt}
	out.LibraryName, _ = s.Store.LibraryName(r.Context(), i.LibraryID)
	switch i.Status {
	case store.ImportDone:
		out.Progress = 1
		id := importer.AudiobookID(i)
		if _, err := s.Store.Audiobook(r.Context(), id); err == nil {
			out.AudiobookID = id
		}
	case store.ImportDownloading:
		out.Progress = s.Importer.Progress(i.ID)
	}
	return out
}

// importsOpen reports whether the caller may use Playlist Import: it must be
// set up, and the caller an Importer (ADR 0010). Otherwise it answers 404.
func (s *Server) importsOpen(w http.ResponseWriter, r *http.Request) (store.Listener, bool) {
	c, _ := callerFrom(r.Context())
	if s.Importer == nil || !c.Listener.IsImporter() {
		writeError(w, http.StatusNotFound, "not_found", "No such API route")
		return c.Listener, false
	}
	return c.Listener, true
}

// startImport begins a YouTube Import of a video or a playlist into a Library
// the caller can see (ADR 0008, ADR 0012). A link that names both needs kind.
func (s *Server) startImport(w http.ResponseWriter, r *http.Request) {
	l, ok := s.importsOpen(w, r)
	if !ok {
		return
	}
	var body struct {
		URL       string `json:"url"`
		LibraryID string `json:"libraryId"`
		Kind      string `json:"kind"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	kind, u, err := importer.Resolve(body.URL, body.Kind)
	switch {
	case errors.Is(err, importer.ErrChooseKind):
		writeError(w, http.StatusBadRequest, "choose_kind", "This video is part of a playlist: choose the video or the whole playlist")
		return
	case errors.Is(err, importer.ErrWrongKind):
		writeError(w, http.StatusBadRequest, "invalid", "That link has no such video or playlist")
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, "invalid", "Paste the link of a YouTube video or playlist")
		return
	}
	var lib *library.Library
	if libs, err := s.Scanner.Libraries(); err == nil {
		for _, x := range libs {
			if x.ID == body.LibraryID {
				lib = &x
			}
		}
	}
	if lib != nil {
		if seen, err := s.Store.CanSeeLibrary(r.Context(), l, lib.ID); err != nil {
			s.internalError(w, err)
			return
		} else if !seen {
			lib = nil
		}
	}
	if lib == nil {
		writeError(w, http.StatusNotFound, "not_found", "No such Library")
		return
	}
	// The Import outlives this request.
	ctx := s.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	imp, err := s.Importer.Start(ctx, l.ID, *lib, kind, u)
	if err != nil {
		s.internalError(w, err)
		return
	}
	imp.ListenerName = l.Name
	s.logger().Info("youtube import requested", "kind", kind, "listener", l.Name, "library", lib.Name, "url", u)
	writeJSON(w, http.StatusAccepted, s.toImportJSON(r, imp))
}

// importsShown is how many Imports the list shows, besides any still running.
const importsShown = 5

// listImports lists the caller's latest Imports, or everyone's for an Admin:
// the importsShown newest the caller hasn't dismissed, and every Import that
// is still running.
func (s *Server) listImports(w http.ResponseWriter, r *http.Request) {
	l, ok := s.importsOpen(w, r)
	if !ok {
		return
	}
	who := l.ID
	if l.Admin {
		who = ""
	}
	imps, err := s.Store.Imports(r.Context(), l.ID, who, 50)
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]importJSON, 0, importsShown)
	for _, i := range imps {
		if len(out) < importsShown || i.Active() {
			out = append(out, s.toImportJSON(r, i))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"imports": out})
}

// dismissImport takes a finished Import off the caller's list. A running
// Import stays, so its progress can't get lost.
func (s *Server) dismissImport(w http.ResponseWriter, r *http.Request) {
	l, ok := s.importsOpen(w, r)
	if !ok {
		return
	}
	i, err := s.Store.Import(r.Context(), r.PathValue("importId"))
	if errors.Is(err, store.ErrNotFound) || (err == nil && !l.Admin && i.ListenerID != l.ID) {
		writeError(w, http.StatusNotFound, "not_found", "No such Import")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	if i.Active() {
		writeError(w, http.StatusConflict, "running", "This Import is still running")
		return
	}
	if err := s.Store.DismissImport(r.Context(), l.ID, i.ID); err != nil {
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getImport returns one Import the caller started, or any for an Admin.
func (s *Server) getImport(w http.ResponseWriter, r *http.Request) {
	l, ok := s.importsOpen(w, r)
	if !ok {
		return
	}
	i, err := s.Store.Import(r.Context(), r.PathValue("importId"))
	if errors.Is(err, store.ErrNotFound) || (err == nil && !l.Admin && i.ListenerID != l.ID) {
		writeError(w, http.StatusNotFound, "not_found", "No such Import")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.toImportJSON(r, i))
}

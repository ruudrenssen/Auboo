package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/ruudrenssen/auboo/backend/internal/library"
)

// Admins add and remove Libraries (ADR 0011). Removing only unlists: the
// Library Folder and its books stay on disk, and adding the same name back
// lists it again.

type unlistedJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Server) addLibrary(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	lib, created, err := s.Scanner.AddLibrary(r.Context(), body.Name)
	switch {
	case errors.Is(err, library.ErrBadLibraryName):
		msg := strings.TrimPrefix(err.Error(), library.ErrBadLibraryName.Error()+": ")
		writeError(w, http.StatusBadRequest, "invalid", strings.ToUpper(msg[:1])+msg[1:])
		return
	case errors.Is(err, library.ErrLibraryExists):
		writeError(w, http.StatusConflict, "exists", "There is already a Library or file with that name")
		return
	case errors.Is(err, library.ErrNotWritable):
		s.logger().Warn("can't create Library Folder", "err", err)
		writeError(w, http.StatusConflict, "not_writable",
			"Auboo may not create folders in the audiobook folder. Mount it writable (drop :ro) and make sure user 1000 can write to it.")
		return
	case err != nil:
		s.internalError(w, err)
		return
	}
	if err := s.Store.AddLibrary(r.Context(), lib.ID, lib.Name); err != nil {
		s.internalError(w, err)
		return
	}
	s.logger().Info("library added", "library", lib.Name, "created", created)
	s.scanInBackground(lib.ID)
	writeJSON(w, http.StatusCreated, libraryJSON{ID: lib.ID, Name: lib.Name, Scanning: true})
}

func (s *Server) removeLibrary(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("libraryId")
	if s.Scanner.IsScanning(id) {
		// The running Scan would store the Library again when it ends.
		writeError(w, http.StatusConflict, "scanning", "This Library is being scanned. Try again when the Scan is over.")
		return
	}
	err := s.Scanner.RemoveLibrary(r.Context(), id)
	if errors.Is(err, library.ErrUnknownLibrary) {
		writeError(w, http.StatusNotFound, "not_found", "No such Library")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.logger().Info("library removed (unlisted)", "library", id)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listUnlisted(w http.ResponseWriter, r *http.Request) {
	libs, err := s.Scanner.UnlistedLibraries(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]unlistedJSON, 0, len(libs))
	for _, l := range libs {
		out = append(out, unlistedJSON{ID: l.ID, Name: l.Name})
	}
	writeJSON(w, http.StatusOK, map[string]any{"libraries": out})
}

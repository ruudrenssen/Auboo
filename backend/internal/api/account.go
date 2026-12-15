package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// listenerJSON is a Listener as the API shows it. The password hash never leaves the service.
type listenerJSON struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Admin        bool   `json:"admin"`
	AllLibraries bool   `json:"allLibraries"`
	// MayImport is the Admin's tick; Importer also counts Admins (ADR 0010).
	MayImport bool      `json:"mayImport"`
	Importer  bool      `json:"importer"`
	CreatedAt time.Time `json:"createdAt"`
}

func toListenerJSON(l store.Listener) listenerJSON {
	return listenerJSON{ID: l.ID, Name: l.Name, Admin: l.Admin, AllLibraries: l.AllLibraries,
		MayImport: l.MayImport, Importer: l.IsImporter(), CreatedAt: l.CreatedAt}
}

// listenerWithAccessJSON is a Listener as the Admin sees them, with their Library Access.
type listenerWithAccessJSON struct {
	listenerJSON
	LibraryIDs []string `json:"libraryIds"`
}

// readJSON decodes a small JSON body, writing a 400 when it is not valid.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "The request body is not valid JSON for this route")
		return false
	}
	return true
}

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// getSetup tells the Web Player whether Setup is still open (ADR 0005).
func (s *Server) getSetup(w http.ResponseWriter, r *http.Request) {
	n, err := s.Store.ListenerCount(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"needed": n == 0})
}

// setup creates the first Admin and signs them in.
func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	c.Name = strings.TrimSpace(c.Name)
	if msg := validateName(c.Name) + validatePassword(c.Password); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	hash, err := HashPassword(c.Password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	l, err := s.Store.CreateFirstAdmin(r.Context(), c.Name, hash)
	if errors.Is(err, store.ErrSetupDone) {
		writeError(w, http.StatusConflict, "setup_done", "Setup is already done. Sign in instead.")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.logger().Info("setup done: first Admin created", "name", l.Name)
	s.startSession(w, r, l, http.StatusCreated)
}

// signIn starts a Session for a name and password (ADR 0006).
func (s *Server) signIn(w http.ResponseWriter, r *http.Request) {
	ip, now := clientIP(r), s.now()
	if s.limiter.blocked(ip, now) {
		writeError(w, http.StatusTooManyRequests, "too_many_attempts", "Too many wrong passwords. Try again in 15 minutes.")
		return
	}
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	l, err := s.Store.ListenerByName(r.Context(), strings.TrimSpace(c.Name))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.internalError(w, err)
		return
	}
	hash := l.PasswordHash
	if err != nil {
		hash = dummyHash
	}
	if !checkPassword(hash, c.Password) || err != nil {
		s.limiter.fail(ip, now)
		writeError(w, http.StatusUnauthorized, "wrong_credentials", "That name and password don't match")
		return
	}
	s.limiter.reset(ip)
	s.startSession(w, r, l, http.StatusOK)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, l store.Listener, status int) {
	now := s.now()
	tok, hash := NewToken()
	ua := r.UserAgent()
	if len(ua) > 300 {
		ua = ua[:300]
	}
	sess := store.Session{TokenHash: hash, ListenerID: l.ID, UserAgent: ua, CreatedAt: now, LastUsedAt: now, ExpiresAt: now.Add(SessionLifetime)}
	if err := s.Store.CreateSession(r.Context(), sess); err != nil {
		s.internalError(w, err)
		return
	}
	setSessionCookie(w, r, tok, sess.ExpiresAt)
	writeJSON(w, status, toListenerJSON(l))
}

// signOut ends the caller's Session. For a Paired Player, it Unpairs itself.
func (s *Server) signOut(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	if c.Player != nil {
		if err := s.Store.DeletePlayer(r.Context(), c.Listener.ID, c.Player.ID); err != nil {
			s.internalError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := s.Store.DeleteSession(r.Context(), c.Session.TokenHash); err != nil {
		s.internalError(w, err)
		return
	}
	clearSessionCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	writeJSON(w, http.StatusOK, struct {
		listenerJSON
		// PlaylistImport: the Web Player shows the Import page (ADR 0009, ADR 0010).
		PlaylistImport bool `json:"playlistImport"`
	}{toListenerJSON(c.Listener), s.Importer != nil && c.Listener.IsImporter()})
}

// changePassword lets a Listener change their own password. Their other
// Sessions end, this one stays signed in.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	var body struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if !checkPassword(c.Listener.PasswordHash, body.CurrentPassword) {
		writeError(w, http.StatusForbidden, "wrong_credentials", "The current password is not right")
		return
	}
	if msg := validatePassword(body.NewPassword); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	hash, err := HashPassword(body.NewPassword)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if err := s.Store.SetPassword(r.Context(), c.Listener.ID, hash, c.Session.TokenHash); err != nil {
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Admin: manage Listeners.

func (s *Server) listListeners(w http.ResponseWriter, r *http.Request) {
	ls, err := s.Store.Listeners(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	access, err := s.Store.LibraryAccess(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]listenerWithAccessJSON, 0, len(ls))
	for _, l := range ls {
		out = append(out, listenerWithAccessJSON{toListenerJSON(l), orEmpty(access[l.ID])})
	}
	writeJSON(w, http.StatusOK, map[string]any{"listeners": out})
}

func (s *Server) createListener(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Password string `json:"password"`
		Admin    bool   `json:"admin"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if msg := validateName(body.Name) + validatePassword(body.Password); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	hash, err := HashPassword(body.Password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	l, err := s.Store.CreateListener(r.Context(), body.Name, hash, body.Admin)
	if errors.Is(err, store.ErrNameTaken) {
		writeError(w, http.StatusConflict, "name_taken", "There is already a Listener with that name")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toListenerJSON(l))
}

func (s *Server) deleteListener(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	id := r.PathValue("listenerId")
	if id == c.Listener.ID {
		writeError(w, http.StatusConflict, "self", "You can't remove yourself")
		return
	}
	switch err := s.Store.DeleteListener(r.Context(), id); {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such Listener")
	case errors.Is(err, store.ErrLastAdmin):
		writeError(w, http.StatusConflict, "last_admin", "The last Admin can't be removed")
	case err != nil:
		s.internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// resetPassword lets an Admin set a new password for a Listener, which signs them out everywhere.
func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if msg := validatePassword(body.Password); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	hash, err := HashPassword(body.Password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	// An Admin resetting their own password stays signed in here.
	c, _ := callerFrom(r.Context())
	id, keep := r.PathValue("listenerId"), ""
	if id == c.Listener.ID {
		keep = c.Session.TokenHash
	}
	switch err := s.Store.SetPassword(r.Context(), id, hash, keep); {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such Listener")
	case err != nil:
		s.internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// setLibraryAccess lets an Admin choose which Libraries a Listener sees.
func (s *Server) setLibraryAccess(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AllLibraries bool     `json:"allLibraries"`
		LibraryIDs   []string `json:"libraryIds"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	for _, id := range body.LibraryIDs {
		ok, err := s.Store.LibraryExists(r.Context(), id)
		if err != nil {
			s.internalError(w, err)
			return
		}
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid", "No such Library: "+id)
			return
		}
	}
	id := r.PathValue("listenerId")
	switch err := s.Store.SetLibraryAccess(r.Context(), id, body.AllLibraries, body.LibraryIDs); {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such Listener")
	case err != nil:
		s.internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// setMayImport lets an Admin make a Listener an Importer (ADR 0010).
func (s *Server) setMayImport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		MayImport bool `json:"mayImport"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	switch err := s.Store.SetMayImport(r.Context(), r.PathValue("listenerId"), body.MayImport); {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such Listener")
	case err != nil:
		s.internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

package api

import (
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// The position follows the Listener from Player to Player. Each Player saves
// it with the time it was reached; the most recent one wins.

type progressJSON struct {
	Track    int       `json:"track"`
	Position float64   `json:"position"`
	SavedAt  time.Time `json:"savedAt"`
}

func toProgressJSON(p store.Progress) progressJSON {
	return progressJSON{Track: p.Track, Position: p.Position, SavedAt: p.SavedAt}
}

// getProgress returns the caller's position in an Audiobook, or null.
func (s *Server) getProgress(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadAudiobook(w, r)
	if !ok {
		return
	}
	c, _ := callerFrom(r.Context())
	p, err := s.Store.Progress(r.Context(), c.Listener.ID, b.ID)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"progress": nil})
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"progress": toProgressJSON(p)})
}

// saveProgress stores the caller's position in an Audiobook and returns the
// one that is now stored, which is newer if another Player saved later.
func (s *Server) saveProgress(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadAudiobook(w, r)
	if !ok {
		return
	}
	var body struct {
		Track    int        `json:"track"`
		Position float64    `json:"position"`
		SavedAt  *time.Time `json:"savedAt"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.Track < 0 || body.Track >= len(b.Tracks) {
		writeError(w, http.StatusBadRequest, "invalid", "No such Track")
		return
	}
	if math.IsNaN(body.Position) || body.Position < 0 {
		writeError(w, http.StatusBadRequest, "invalid", "position must be 0 or more seconds")
		return
	}
	body.Position = math.Min(body.Position, b.Tracks[body.Track].DurationSeconds)
	// A Player's clock may be off: a save is never later than now.
	now := s.now()
	savedAt := now
	if body.SavedAt != nil && body.SavedAt.Before(now) {
		savedAt = *body.SavedAt
	}
	c, _ := callerFrom(r.Context())
	p, err := s.Store.SaveProgress(r.Context(), c.Listener.ID, store.Progress{
		AudiobookID: b.ID, Track: body.Track, Position: body.Position, SavedAt: savedAt})
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"progress": toProgressJSON(p)})
}

// finishedWithin is how close to the end an Audiobook counts as finished:
// 30 seconds, or 5% for very short ones.
func finishedWithin(duration float64) float64 { return math.Min(30, duration*0.05) }

// continueListening lists the Audiobooks the caller is part-way through,
// most recently played first, for a "Continue listening" row.
func (s *Server) continueListening(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	recent, err := s.Store.RecentProgress(r.Context(), c.Listener.ID, 50)
	if err != nil {
		s.internalError(w, err)
		return
	}
	type entry struct {
		Audiobook audiobookSummaryJSON `json:"audiobook"`
		Progress  progressJSON         `json:"progress"`
		// BookSeconds is the position in the whole Audiobook.
		BookSeconds float64 `json:"bookSeconds"`
	}
	out := []entry{}
	for _, p := range recent {
		if len(out) == 12 {
			break
		}
		b, err := s.Store.Audiobook(r.Context(), p.AudiobookID)
		if errors.Is(err, store.ErrNotFound) {
			continue // no longer in the Library
		}
		if err != nil {
			s.internalError(w, err)
			return
		}
		if ok, err := s.Store.CanSeeLibrary(r.Context(), c.Listener, b.LibraryID); err != nil {
			s.internalError(w, err)
			return
		} else if !ok {
			continue
		}
		at := bookSeconds(b, p)
		if at <= 0 || at > b.DurationSeconds-finishedWithin(b.DurationSeconds) {
			continue // not started, or finished
		}
		out = append(out, entry{Audiobook: summaryJSON(b), Progress: toProgressJSON(p), BookSeconds: at})
	}
	writeJSON(w, http.StatusOK, map[string]any{"audiobooks": out})
}

// bookSeconds turns a place in a Track into a time in the whole Audiobook.
func bookSeconds(b library.Audiobook, p store.Progress) float64 {
	t := p.Position
	for i := 0; i < p.Track && i < len(b.Tracks); i++ {
		t += b.Tracks[i].DurationSeconds
	}
	return t
}

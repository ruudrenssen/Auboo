// Package api serves the Auboo REST API described in docs/api/openapi.yaml.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/cover"
	"github.com/ruudrenssen/auboo/backend/internal/importer"
	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// Prefix is the base path of every API route.
const Prefix = "/api/v1"

// Server holds what the HTTP handlers need.
type Server struct {
	Version string
	Log     *slog.Logger
	Store   *store.Store
	Scanner *library.Scanner
	Covers  *cover.Cache
	// Transcoder runs ffmpeg for Streams in formats other than the original.
	Transcoder *Transcoder
	// Importer runs Playlist Imports; nil when no metube is set up (ADR 0009).
	Importer *importer.Importer
	// Ctx bounds background work started by requests, such as a Scan.
	Ctx context.Context
	// Now returns the current time; nil means time.Now. Tests set it.
	Now func() time.Time

	limiter signInLimiter
}

// Handler returns the router for all API routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	// Open to everyone: health, Setup and signing in (ADR 0005, ADR 0006).
	mux.HandleFunc("GET "+Prefix+"/health", s.health)
	mux.HandleFunc("GET "+Prefix+"/setup", s.getSetup)
	mux.HandleFunc("POST "+Prefix+"/setup", s.setup)
	mux.HandleFunc("POST "+Prefix+"/session", s.signIn)
	// An App or Device asks to pair, then collects its token (ADR 0003).
	mux.HandleFunc("POST "+Prefix+"/pair", s.startPairing)
	mux.HandleFunc("POST "+Prefix+"/pair/token", s.pairingToken)

	// Any signed-in Listener.
	mux.HandleFunc("DELETE "+Prefix+"/session", s.signedIn(s.signOut))
	mux.HandleFunc("GET "+Prefix+"/me", s.signedIn(s.getMe))
	mux.HandleFunc("PUT "+Prefix+"/me/password", s.signedIn(s.changePassword))
	mux.HandleFunc("GET "+Prefix+"/pair/waiting", s.signedIn(s.waitingNearby))
	mux.HandleFunc("POST "+Prefix+"/pair/confirm", s.signedIn(s.confirmPairing))
	mux.HandleFunc("GET "+Prefix+"/players", s.signedIn(s.listPlayers))
	mux.HandleFunc("PATCH "+Prefix+"/players/{playerId}", s.signedIn(s.renamePlayer))
	mux.HandleFunc("DELETE "+Prefix+"/players/{playerId}", s.signedIn(s.removePlayer))
	mux.HandleFunc("GET "+Prefix+"/libraries", s.signedIn(s.listLibraries))
	mux.HandleFunc("GET "+Prefix+"/libraries/{libraryId}/audiobooks", s.signedIn(s.listAudiobooks))
	mux.HandleFunc("GET "+Prefix+"/libraries/{libraryId}/series", s.signedIn(s.listSeries))
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}", s.signedIn(s.getAudiobook))
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/cover", s.signedIn(s.getCover))
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/tracks/{trackIndex}/stream", s.signedIn(s.streamTrack))
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/tracks/{trackIndex}/download", s.signedIn(s.downloadTrack))
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/download", s.signedIn(s.downloadAudiobook))
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/progress", s.signedIn(s.getProgress))
	mux.HandleFunc("PUT "+Prefix+"/audiobooks/{audiobookId}/progress", s.signedIn(s.saveProgress))
	mux.HandleFunc("GET "+Prefix+"/me/continue", s.signedIn(s.continueListening))

	// Importers (ADR 0010); a 404 for everyone else, or without metube.
	mux.HandleFunc("GET "+Prefix+"/imports", s.signedIn(s.listImports))
	mux.HandleFunc("POST "+Prefix+"/imports", s.signedIn(s.startImport))
	mux.HandleFunc("GET "+Prefix+"/imports/{importId}", s.signedIn(s.getImport))
	mux.HandleFunc("POST "+Prefix+"/imports/{importId}/dismiss", s.signedIn(s.dismissImport))

	// Admins only.
	mux.HandleFunc("POST "+Prefix+"/libraries", s.adminOnly(s.addLibrary))
	mux.HandleFunc("GET "+Prefix+"/libraries/unlisted", s.adminOnly(s.listUnlisted))
	mux.HandleFunc("DELETE "+Prefix+"/libraries/{libraryId}", s.adminOnly(s.removeLibrary))
	mux.HandleFunc("POST "+Prefix+"/libraries/{libraryId}/scan", s.adminOnly(s.startScan))
	mux.HandleFunc("GET "+Prefix+"/listeners", s.adminOnly(s.listListeners))
	mux.HandleFunc("POST "+Prefix+"/listeners", s.adminOnly(s.createListener))
	mux.HandleFunc("DELETE "+Prefix+"/listeners/{listenerId}", s.adminOnly(s.deleteListener))
	mux.HandleFunc("PUT "+Prefix+"/listeners/{listenerId}/password", s.adminOnly(s.resetPassword))
	mux.HandleFunc("PUT "+Prefix+"/listeners/{listenerId}/access", s.adminOnly(s.setLibraryAccess))
	mux.HandleFunc("PUT "+Prefix+"/listeners/{listenerId}/import", s.adminOnly(s.setMayImport))

	mux.HandleFunc(Prefix+"/", s.notFound)
	return sameSite(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": s.Version})
}

func (s *Server) notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "No such API route")
}

// Error is the body of every non-2xx JSON response.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]Error{"error": {Code: code, Message: msg}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

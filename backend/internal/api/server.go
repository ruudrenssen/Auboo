// Package api serves the Auboo REST API described in docs/api/openapi.yaml.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/ruudrenssen/auboo/backend/internal/cover"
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
	// Ctx bounds background work started by requests, such as a Scan.
	Ctx context.Context
}

// Handler returns the router for all API routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+Prefix+"/health", s.health)
	mux.HandleFunc("GET "+Prefix+"/libraries", s.listLibraries)
	mux.HandleFunc("GET "+Prefix+"/libraries/{libraryId}/audiobooks", s.listAudiobooks)
	mux.HandleFunc("GET "+Prefix+"/libraries/{libraryId}/series", s.listSeries)
	mux.HandleFunc("POST "+Prefix+"/libraries/{libraryId}/scan", s.startScan)
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}", s.getAudiobook)
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/cover", s.getCover)
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/tracks/{trackIndex}/stream", s.streamTrack)
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/tracks/{trackIndex}/download", s.downloadTrack)
	mux.HandleFunc("GET "+Prefix+"/audiobooks/{audiobookId}/download", s.downloadAudiobook)
	mux.HandleFunc(Prefix+"/", s.notFound)
	return mux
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

// Package api serves the Auboo REST API described in docs/api/openapi.yaml.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Prefix is the base path of every API route.
const Prefix = "/api/v1"

// Server holds what the HTTP handlers need.
type Server struct {
	Version string
	Log     *slog.Logger
}

// Handler returns the router for all API routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+Prefix+"/health", s.health)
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

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func do(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	s := &Server{Version: "test"}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestHealth(t *testing.T) {
	rec := do(t, http.MethodGet, "/api/v1/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" || body["version"] != "test" {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestUnknownRouteIsJSON404(t *testing.T) {
	rec := do(t, http.MethodGet, "/api/v1/nope")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]Error
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["error"].Code != "not_found" {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestHealthRejectsPost(t *testing.T) {
	rec := do(t, http.MethodPost, "/api/v1/health")
	if rec.Code == http.StatusOK {
		t.Fatal("POST /health should not succeed")
	}
}

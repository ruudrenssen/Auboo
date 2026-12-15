package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// asAdmin wraps h so every request without credentials is made by a signed-in Admin.
func asAdmin(t *testing.T, db *store.Store, h http.Handler) http.Handler {
	t.Helper()
	ctx := context.Background()
	hash, _ := HashPassword("test-password")
	l, err := db.CreateFirstAdmin(ctx, "Admin", hash)
	if err != nil {
		t.Fatal(err)
	}
	tok, tokHash := NewToken()
	now := time.Now()
	if err := db.CreateSession(ctx, store.Session{TokenHash: tokHash, ListenerID: l.ID, CreatedAt: now, LastUsedAt: now, ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		h.ServeHTTP(w, r)
	})
}

type authEnv struct {
	t     *testing.T
	srv   *httptest.Server
	db    *store.Store
	clock time.Time
}

func newAuthEnv(t *testing.T) *authEnv {
	db, err := store.Open(filepath.Join(t.TempDir(), "auboo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	e := &authEnv{t: t, db: db, clock: time.Now()}
	s := &Server{Version: "test", Store: db, Now: func() time.Time { return e.clock }}
	e.srv = httptest.NewServer(s.Handler())
	t.Cleanup(e.srv.Close)
	return e
}

// client is a browser with its own cookie jar.
func (e *authEnv) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func (e *authEnv) call(c *http.Client, method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, e.srv.URL+Prefix+path, rd)
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestSetupCreatesFirstAdminOnce(t *testing.T) {
	e := newAuthEnv(t)
	admin := e.client()

	if code, body := e.call(admin, "GET", "/setup", nil); code != 200 || body["needed"] != true {
		t.Fatalf("setup before: %d %v", code, body)
	}
	if code, _ := e.call(admin, "POST", "/setup", credentials{"Rudy", "short"}); code != 400 {
		t.Fatalf("short password: %d", code)
	}
	code, body := e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	if code != 201 || body["admin"] != true || body["name"] != "Rudy" {
		t.Fatalf("setup: %d %v", code, body)
	}
	// Setup signed Rudy in.
	if code, body := e.call(admin, "GET", "/me", nil); code != 200 || body["name"] != "Rudy" {
		t.Fatalf("me after setup: %d %v", code, body)
	}
	// It can't run twice.
	if code, _ := e.call(e.client(), "POST", "/setup", credentials{"Mallory", "correct horse"}); code != 409 {
		t.Fatalf("second setup: %d", code)
	}
	if code, body := e.call(admin, "GET", "/setup", nil); code != 200 || body["needed"] != false {
		t.Fatalf("setup after: %d %v", code, body)
	}
}

func TestEveryRouteNeedsSignIn(t *testing.T) {
	e := newAuthEnv(t)
	c := e.client()
	for _, r := range []struct{ method, path string }{
		{"GET", "/me"}, {"GET", "/libraries"}, {"GET", "/libraries/x/audiobooks"}, {"GET", "/libraries/x/series"},
		{"POST", "/libraries/x/scan"}, {"GET", "/audiobooks/x"}, {"GET", "/audiobooks/x/cover"},
		{"GET", "/audiobooks/x/tracks/0/stream"}, {"GET", "/audiobooks/x/tracks/0/download"},
		{"GET", "/audiobooks/x/download"}, {"GET", "/listeners"}, {"DELETE", "/session"},
		{"GET", "/pair/waiting"}, {"POST", "/pair/confirm"}, {"GET", "/players"},
		{"PATCH", "/players/x"}, {"DELETE", "/players/x"},
		{"GET", "/audiobooks/x/progress"}, {"PUT", "/audiobooks/x/progress"}, {"GET", "/me/continue"},
	} {
		if code, _ := e.call(c, r.method, r.path, nil); code != 401 {
			t.Errorf("%s %s without a Session: %d, want 401", r.method, r.path, code)
		}
	}
	if code, _ := e.call(c, "GET", "/health", nil); code != 200 {
		t.Errorf("health: %d", code)
	}
}

func TestSignInSignOutAndListeners(t *testing.T) {
	e := newAuthEnv(t)
	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})

	// The Admin adds a Listener.
	code, body := e.call(admin, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	if code != 201 || body["admin"] != false {
		t.Fatalf("create: %d %v", code, body)
	}
	kidID := body["id"].(string)
	if code, _ := e.call(admin, "POST", "/listeners", map[string]any{"name": "kid", "password": "kid-password"}); code != 409 {
		t.Fatalf("duplicate name (any case): %d", code)
	}

	// The Listener signs in, but can't manage Listeners or start a Scan.
	kid := e.client()
	if code, _ := e.call(kid, "POST", "/session", credentials{"Kid", "wrong-password"}); code != 401 {
		t.Fatalf("wrong password: %d", code)
	}
	if code, _ := e.call(kid, "POST", "/session", credentials{"Nobody", "kid-password"}); code != 401 {
		t.Fatalf("unknown name: %d", code)
	}
	if code, body := e.call(kid, "POST", "/session", credentials{"kid", "kid-password"}); code != 200 || body["name"] != "Kid" {
		t.Fatalf("sign in: %d %v", code, body)
	}
	if code, _ := e.call(kid, "GET", "/listeners", nil); code != 403 {
		t.Fatalf("listeners as Listener: %d", code)
	}
	if code, _ := e.call(kid, "POST", "/libraries/x/scan", nil); code != 403 {
		t.Fatalf("scan as Listener: %d", code)
	}

	// The Listener changes their password; the old one stops working.
	if code, _ := e.call(kid, "PUT", "/me/password", map[string]string{"currentPassword": "nope", "newPassword": "new-kid-password"}); code != 403 {
		t.Fatalf("change with wrong current: %d", code)
	}
	if code, _ := e.call(kid, "PUT", "/me/password", map[string]string{"currentPassword": "kid-password", "newPassword": "new-kid-password"}); code != 204 {
		t.Fatalf("change password: %d", code)
	}
	if code, _ := e.call(kid, "GET", "/me", nil); code != 200 {
		t.Fatalf("still signed in after change: %d", code)
	}
	if code, _ := e.call(e.client(), "POST", "/session", credentials{"Kid", "kid-password"}); code != 401 {
		t.Fatalf("old password: %d", code)
	}

	// An Admin reset signs the Listener out everywhere.
	if code, _ := e.call(admin, "PUT", "/listeners/"+kidID+"/password", map[string]string{"password": "reset-password"}); code != 204 {
		t.Fatalf("reset: %d", code)
	}
	if code, _ := e.call(kid, "GET", "/me", nil); code != 401 {
		t.Fatalf("signed in after reset: %d", code)
	}

	// Signing out ends only that Session.
	if code, _ := e.call(kid, "POST", "/session", credentials{"Kid", "reset-password"}); code != 200 {
		t.Fatalf("sign in after reset: %d", code)
	}
	if code, _ := e.call(kid, "DELETE", "/session", nil); code != 204 {
		t.Fatalf("sign out: %d", code)
	}
	if code, _ := e.call(kid, "GET", "/me", nil); code != 401 {
		t.Fatalf("me after sign out: %d", code)
	}
	if code, _ := e.call(admin, "GET", "/me", nil); code != 200 {
		t.Fatalf("admin signed out too: %d", code)
	}

	// Removing Listeners: not yourself, and never the last Admin.
	code, body = e.call(admin, "GET", "/listeners", nil)
	if code != 200 || len(body["listeners"].([]any)) != 2 {
		t.Fatalf("list: %d %v", code, body)
	}
	if code, _ := e.call(admin, "DELETE", "/listeners/"+kidID, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := e.call(admin, "DELETE", "/listeners/"+kidID, nil); code != 404 {
		t.Fatalf("delete twice: %d", code)
	}
}

func TestCannotRemoveSelfOrLastAdmin(t *testing.T) {
	e := newAuthEnv(t)
	admin := e.client()
	_, me := e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	if code, _ := e.call(admin, "DELETE", "/listeners/"+me["id"].(string), nil); code != 409 {
		t.Fatalf("delete self: %d", code)
	}
	ctx := context.Background()
	if err := e.db.DeleteListener(ctx, me["id"].(string)); err != store.ErrLastAdmin {
		t.Fatalf("store let the last Admin go: %v", err)
	}
}

func TestSessionExpiresAndRenews(t *testing.T) {
	e := newAuthEnv(t)
	c := e.client()
	e.call(c, "POST", "/setup", credentials{"Rudy", "correct horse"})

	// Used every 80 days, the Session keeps renewing.
	for range 3 {
		e.clock = e.clock.Add(80 * 24 * time.Hour)
		if code, _ := e.call(c, "GET", "/me", nil); code != 200 {
			t.Fatalf("renewed Session rejected: %d", code)
		}
	}
	// Unused for more than 90 days, it ends.
	e.clock = e.clock.Add(91 * 24 * time.Hour)
	if code, _ := e.call(c, "GET", "/me", nil); code != 401 {
		t.Fatalf("expired Session accepted: %d", code)
	}
}

func TestSessionCookieFlags(t *testing.T) {
	e := newAuthEnv(t)
	b, _ := json.Marshal(credentials{"Rudy", "correct horse"})
	req, _ := http.NewRequest("POST", e.srv.URL+Prefix+"/setup", bytes.NewReader(b))
	req.Header.Set("X-Forwarded-Proto", "https")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	sc := res.Header.Get("Set-Cookie")
	for _, want := range []string{SessionCookie + "=", "Path=/api/v1", "HttpOnly", "Secure", "SameSite=Lax", "Max-Age="} {
		if !strings.Contains(sc, want) {
			t.Errorf("cookie %q lacks %q", sc, want)
		}
	}
}

func TestCrossSiteWritesAreRefused(t *testing.T) {
	e := newAuthEnv(t)
	b, _ := json.Marshal(credentials{"Rudy", "correct horse"})
	req, _ := http.NewRequest("POST", e.srv.URL+Prefix+"/setup", bytes.NewReader(b))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("cross-site POST: %d", res.StatusCode)
	}
}

func TestTooManyWrongPasswords(t *testing.T) {
	e := newAuthEnv(t)
	e.call(e.client(), "POST", "/setup", credentials{"Rudy", "correct horse"})
	c := e.client()
	for range signInMaxFails {
		e.call(c, "POST", "/session", credentials{"Rudy", "wrong"})
	}
	if code, _ := e.call(c, "POST", "/session", credentials{"Rudy", "correct horse"}); code != 429 {
		t.Fatalf("after %d failures: %d", signInMaxFails, code)
	}
	e.clock = e.clock.Add(signInWindow)
	if code, _ := e.call(c, "POST", "/session", credentials{"Rudy", "correct horse"}); code != 200 {
		t.Fatalf("after waiting: %d", code)
	}
}

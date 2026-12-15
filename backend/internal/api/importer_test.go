package api

import (
	"net/http/httptest"
	"testing"
)

func TestImporters(t *testing.T) {
	s, _ := newTestAPI(t)
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}

	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	_, kidBody := e.call(admin, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	kidID := kidBody["id"].(string)
	kid := e.client()
	e.call(kid, "POST", "/session", credentials{"Kid", "kid-password"})

	// Admins are always Importers; a new Listener is not.
	if _, me := e.call(admin, "GET", "/me", nil); me["importer"] != true || me["mayImport"] != false {
		t.Fatalf("admin /me: %v", me)
	}
	if _, me := e.call(kid, "GET", "/me", nil); me["importer"] != false || me["mayImport"] != false {
		t.Fatalf("new Listener /me: %v", me)
	}

	// Only an Admin can change it, and only for a Listener that exists.
	if code, _ := e.call(kid, "PUT", "/listeners/"+kidID+"/import", map[string]any{"mayImport": true}); code != 403 {
		t.Fatalf("Listener making themselves an Importer: %d", code)
	}
	if code, _ := e.call(admin, "PUT", "/listeners/nobody/import", map[string]any{"mayImport": true}); code != 404 {
		t.Fatalf("unknown Listener: %d", code)
	}

	if code, _ := e.call(admin, "PUT", "/listeners/"+kidID+"/import", map[string]any{"mayImport": true}); code != 204 {
		t.Fatalf("grant: %d", code)
	}
	if _, me := e.call(kid, "GET", "/me", nil); me["importer"] != true || me["mayImport"] != true {
		t.Fatalf("Importer /me: %v", me)
	}
	_, list := e.call(admin, "GET", "/listeners", nil)
	for _, l := range list["listeners"].([]any) {
		m := l.(map[string]any)
		if m["name"] == "Kid" && m["mayImport"] != true {
			t.Fatalf("listeners list: %v", m)
		}
	}

	if code, _ := e.call(admin, "PUT", "/listeners/"+kidID+"/import", map[string]any{"mayImport": false}); code != 204 {
		t.Fatalf("revoke: %d", code)
	}
	if _, me := e.call(kid, "GET", "/me", nil); me["importer"] != false {
		t.Fatalf("after revoke /me: %v", me)
	}
}

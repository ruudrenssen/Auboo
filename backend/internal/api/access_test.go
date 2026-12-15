package api

import (
	"net/http/httptest"
	"testing"
)

func TestLibraryAccess(t *testing.T) {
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

	// The Admin sees both Libraries.
	_, body := e.call(admin, "GET", "/libraries", nil)
	libs := body["libraries"].([]any)
	if len(libs) != 2 {
		t.Fatalf("admin libraries: %v", body)
	}
	ids := map[string]string{}
	for _, l := range libs {
		m := l.(map[string]any)
		ids[m["name"].(string)] = m["id"].(string)
	}
	fiction, kids := ids["Fiction"], ids["Kids"]
	_, page := e.call(admin, "GET", "/libraries/"+fiction+"/audiobooks", nil)
	book := page["audiobooks"].([]any)[0].(map[string]any)["id"].(string)

	// A new Listener sees nothing, and every path into Fiction is a 404.
	if _, body := e.call(kid, "GET", "/libraries", nil); len(body["libraries"].([]any)) != 0 {
		t.Fatalf("new Listener sees %v", body)
	}
	for _, p := range []string{
		"/libraries/" + fiction + "/audiobooks", "/libraries/" + fiction + "/series",
		"/audiobooks/" + book, "/audiobooks/" + book + "/cover",
		"/audiobooks/" + book + "/tracks/0/stream", "/audiobooks/" + book + "/tracks/0/download",
		"/audiobooks/" + book + "/download",
	} {
		if code, _ := e.call(kid, "GET", p, nil); code != 404 {
			t.Errorf("GET %s without Library Access: %d, want 404", p, code)
		}
	}

	// Only an Admin grants Library Access, and only to Libraries that exist.
	if code, _ := e.call(kid, "PUT", "/listeners/"+kidID+"/access", map[string]any{"allLibraries": true}); code != 403 {
		t.Fatalf("Listener granting access: %d", code)
	}
	if code, _ := e.call(admin, "PUT", "/listeners/"+kidID+"/access", map[string]any{"libraryIds": []string{"nope"}}); code != 400 {
		t.Fatalf("unknown Library: %d", code)
	}
	if code, _ := e.call(admin, "PUT", "/listeners/nobody/access", map[string]any{"libraryIds": []string{}}); code != 404 {
		t.Fatalf("unknown Listener: %d", code)
	}

	// Kids only: Fiction stays hidden.
	if code, _ := e.call(admin, "PUT", "/listeners/"+kidID+"/access", map[string]any{"libraryIds": []string{kids}}); code != 204 {
		t.Fatalf("grant Kids: %d", code)
	}
	_, body = e.call(kid, "GET", "/libraries", nil)
	if l := body["libraries"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != kids {
		t.Fatalf("Kid sees %v", body)
	}
	if code, _ := e.call(kid, "GET", "/libraries/"+kids+"/audiobooks", nil); code != 200 {
		t.Fatalf("Kids audiobooks: %d", code)
	}
	if code, _ := e.call(kid, "GET", "/audiobooks/"+book, nil); code != 404 {
		t.Fatalf("Fiction book with Kids access: %d", code)
	}
	_, body = e.call(admin, "GET", "/listeners", nil)
	for _, l := range body["listeners"].([]any) {
		m := l.(map[string]any)
		if m["id"] == kidID && (len(m["libraryIds"].([]any)) != 1 || m["allLibraries"] != false) {
			t.Fatalf("listed access: %v", m)
		}
	}

	// All Libraries: everything, without listing them.
	e.call(admin, "PUT", "/listeners/"+kidID+"/access", map[string]any{"allLibraries": true, "libraryIds": []string{}})
	if _, body := e.call(kid, "GET", "/libraries", nil); len(body["libraries"].([]any)) != 2 {
		t.Fatalf("all Libraries: %v", body)
	}
	if code, _ := e.call(kid, "GET", "/audiobooks/"+book+"/tracks/0/stream", nil); code != 200 {
		t.Fatalf("stream with all Libraries: %d", code)
	}
	if _, me := e.call(kid, "GET", "/me", nil); me["allLibraries"] != true {
		t.Fatalf("me: %v", me)
	}
}

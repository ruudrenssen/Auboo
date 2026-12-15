package api

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAddAndRemoveLibraries(t *testing.T) {
	s, root := newTestAPI(t)
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}

	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	_, kidBody := e.call(admin, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	kidID := kidBody["id"].(string)
	kid := e.client()
	e.call(kid, "POST", "/session", credentials{"Kid", "kid-password"})

	names := func() map[string]string {
		t.Helper()
		_, body := e.call(admin, "GET", "/libraries", nil)
		out := map[string]string{}
		for _, l := range body["libraries"].([]any) {
			m := l.(map[string]any)
			out[m["name"].(string)] = m["id"].(string)
		}
		return out
	}
	waitScans := func() {
		t.Helper()
		for i := 0; i < 200; i++ {
			busy := false
			for _, id := range names() {
				busy = busy || s.Scanner.IsScanning(id)
			}
			if !busy {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("Scan didn't end")
	}

	// Only an Admin adds or removes a Library.
	if code, _ := e.call(kid, "POST", "/libraries", map[string]any{"name": "Podcasts"}); code != 403 {
		t.Fatalf("Listener adding: %d", code)
	}
	fiction := names()["Fiction"]
	if code, _ := e.call(kid, "DELETE", "/libraries/"+fiction, nil); code != 403 {
		t.Fatalf("Listener removing: %d", code)
	}

	// Names that can't be a Library Folder.
	for _, bad := range []string{"", "  ", "a/b", `a\b`, ".hidden", "@eaDir", "..", "x\ty"} {
		if code, _ := e.call(admin, "POST", "/libraries", map[string]any{"name": bad}); code != 400 {
			t.Errorf("name %q: %d, want 400", bad, code)
		}
	}
	if code, _ := e.call(admin, "POST", "/libraries", map[string]any{"name": "fiction"}); code != 409 {
		t.Fatalf("existing name: %d, want 409", code)
	}

	// Adding creates the folder and lists the Library at once.
	code, body := e.call(admin, "POST", "/libraries", map[string]any{"name": "  Podcasts "})
	if code != 201 || body["name"] != "Podcasts" {
		t.Fatalf("add: %d %v", code, body)
	}
	if info, err := os.Stat(filepath.Join(root, "Podcasts")); err != nil || !info.IsDir() {
		t.Fatalf("folder not made: %v", err)
	}
	if _, ok := names()["Podcasts"]; !ok {
		t.Fatalf("new Library not listed: %v", names())
	}
	waitScans()

	// Give Kid Fiction, then remove Fiction: unlisted, but its books stay on disk.
	e.call(admin, "PUT", "/listeners/"+kidID+"/access", map[string]any{"libraryIds": []string{fiction}})
	if code, _ := e.call(admin, "DELETE", "/libraries/"+fiction, nil); code != 204 {
		t.Fatalf("remove: %d", code)
	}
	if _, ok := names()["Fiction"]; ok {
		t.Fatal("removed Library still listed")
	}
	if _, err := os.Stat(filepath.Join(root, "Fiction", "Short Stories.m4b")); err != nil {
		t.Fatalf("books deleted: %v", err)
	}
	if code, _ := e.call(kid, "GET", "/libraries/"+fiction+"/audiobooks", nil); code != 404 {
		t.Fatalf("removed Library still readable: %d", code)
	}
	if code, _ := e.call(admin, "DELETE", "/libraries/"+fiction, nil); code != 404 {
		t.Fatalf("remove twice: %d", code)
	}
	_, body = e.call(admin, "GET", "/libraries/unlisted", nil)
	if l := body["libraries"].([]any); len(l) != 1 || l[0].(map[string]any)["name"] != "Fiction" {
		t.Fatalf("unlisted: %v", body)
	}

	// A full Scan doesn't bring it back.
	if err := s.Scanner.ScanAll(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, ok := names()["Fiction"]; ok {
		t.Fatal("Scan listed an unlisted Library")
	}

	// Adding the name back lists it again, with its books and Kid's access.
	if code, body := e.call(admin, "POST", "/libraries", map[string]any{"name": "Fiction"}); code != 201 || body["id"] != fiction {
		t.Fatalf("add back: %d %v", code, body)
	}
	waitScans()
	_, body = e.call(kid, "GET", "/libraries/"+fiction+"/audiobooks", nil)
	if len(body["audiobooks"].([]any)) == 0 {
		t.Fatalf("books after add back: %v", body)
	}
	_, body = e.call(admin, "GET", "/libraries/unlisted", nil)
	if l := body["libraries"].([]any); len(l) != 0 {
		t.Fatalf("still unlisted: %v", body)
	}
}

func TestAddLibraryReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	s, root := newTestAPI(t)
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}
	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})

	os.Chmod(root, 0o555)
	t.Cleanup(func() { os.Chmod(root, 0o755) })
	code, body := e.call(admin, "POST", "/libraries", map[string]any{"name": "Podcasts"})
	if code != 409 || body["error"].(map[string]any)["code"] != "not_writable" {
		t.Fatalf("read-only: %d %v", code, body)
	}
}

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/importer"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// fakeMetube answers the parts of metube's API that Playlist Import uses.
// Each added playlist gets two items; finish() writes the first one's file
// into the library, as metube would, and fails the second.
type fakeMetube struct {
	t    *testing.T
	root string

	mu    sync.Mutex
	added []map[string]any
	items []map[string]any
}

func (f *fakeMetube) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if r.Method == http.MethodPost {
		json.NewDecoder(r.Body).Decode(&body)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.URL.Path {
	case "/browse":
		json.NewEncoder(w).Encode(map[string]any{"status": "ok", "title": "Bedtime: Stories",
			"entries": []map[string]any{{"url": "https://youtu.be/a"}, {"url": "https://youtu.be/b"}}})
	case "/add":
		f.added = append(f.added, body)
		for _, v := range []string{"a", "b"} {
			f.items = append(f.items, map[string]any{"url": "https://youtu.be/" + v, "folder": body["folder"],
				"status": "downloading", "percent": 50.0, "msg": nil})
		}
		json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	case "/history":
		var queue, done []map[string]any
		for _, it := range f.items {
			if it["status"] == "finished" || it["status"] == "error" {
				done = append(done, it)
			} else {
				queue = append(queue, it)
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"queue": queue, "done": done, "pending": []any{}})
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeMetube) finish() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, it := range f.items {
		if it["status"] != "downloading" {
			continue
		}
		if i%2 == 0 {
			tone(f.t, filepath.Join(f.root, it["folder"].(string), "001 - Chapter one.mp3"), "title", "Chapter one")
			it["status"] = "finished"
		} else {
			it["status"], it["msg"] = "error", "Video unavailable"
		}
	}
}

func TestPlaylistImport(t *testing.T) {
	s, root := newTestAPI(t)
	fake := &fakeMetube{t: t, root: root}
	mt := httptest.NewServer(fake)
	t.Cleanup(mt.Close)
	im := &importer.Importer{Metube: &importer.Client{Base: mt.URL}, Store: s.Store, Root: root,
		Scan: s.Scanner.ScanLibrary, Scanning: s.Scanner.IsScanning}
	s.Importer = im
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}

	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	_, kidBody := e.call(admin, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	kidID := kidBody["id"].(string)
	kid := e.client()
	e.call(kid, "POST", "/session", credentials{"Kid", "kid-password"})
	_, body := e.call(admin, "GET", "/libraries", nil)
	ids := map[string]string{}
	for _, l := range body["libraries"].([]any) {
		m := l.(map[string]any)
		ids[m["name"].(string)] = m["id"].(string)
	}
	fiction, kids := ids["Fiction"], ids["Kids"]
	e.call(admin, "PUT", "/listeners/"+kidID+"/access", map[string]any{"libraryIds": []string{kids}})
	const link = "https://www.youtube.com/watch?v=abc&list=PLbedtime"

	// Not an Importer yet: no Import page, and the routes answer 404.
	if _, me := e.call(kid, "GET", "/me", nil); me["playlistImport"] != false {
		t.Fatalf("/me before the tick: %v", me)
	}
	if code, _ := e.call(kid, "POST", "/imports", map[string]any{"url": link, "libraryId": kids}); code != 404 {
		t.Fatalf("import without the tick: %d", code)
	}
	if code, _ := e.call(kid, "GET", "/imports", nil); code != 404 {
		t.Fatalf("list without the tick: %d", code)
	}

	e.call(admin, "PUT", "/listeners/"+kidID+"/import", map[string]any{"mayImport": true})
	if _, me := e.call(kid, "GET", "/me", nil); me["playlistImport"] != true {
		t.Fatalf("/me after the tick: %v", me)
	}
	if code, _ := e.call(kid, "POST", "/imports", map[string]any{"url": "https://www.youtube.com/watch?v=abc", "libraryId": kids}); code != 400 {
		t.Fatalf("no valid video id or playlist: %d", code)
	}
	if code, _ := e.call(kid, "POST", "/imports", map[string]any{"url": link, "libraryId": fiction}); code != 404 {
		t.Fatalf("into a Library Kid can't see: %d", code)
	}

	code, imp := e.call(kid, "POST", "/imports", map[string]any{"url": link, "libraryId": kids})
	if code != 202 || imp["status"] != "starting" || imp["url"] != "https://www.youtube.com/playlist?list=PLbedtime" {
		t.Fatalf("start: %d %v", code, imp)
	}
	id := imp["id"].(string)
	imp = waitStatus(t, e, kid, id, "downloading")
	if imp["title"] != "Bedtime: Stories" || imp["total"] != 2.0 || imp["libraryName"] != "Kids" {
		t.Fatalf("downloading: %v", imp)
	}
	fake.mu.Lock()
	added := fake.added[0]
	fake.mu.Unlock()
	if added["folder"] != "Kids/Bedtime Stories" || added["download_type"] != "audio" || added["url"] != "https://www.youtube.com/playlist?list=PLbedtime" {
		t.Fatalf("sent to metube: %v", added)
	}

	// While metube works, the Import shows how far it is.
	if err := im.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, imp := e.call(kid, "GET", "/imports/"+id, nil); imp["status"] != "downloading" || imp["progress"] != 0.5 {
		t.Fatalf("halfway: %v", imp)
	}

	// The Admin sees every Import; another Importer sees only their own.
	if _, list := e.call(admin, "GET", "/imports", nil); len(list["imports"].([]any)) != 1 ||
		list["imports"].([]any)[0].(map[string]any)["listenerName"] != "Kid" {
		t.Fatalf("admin list: %v", list)
	}
	e.call(admin, "POST", "/listeners", map[string]any{"name": "Sam", "password": "sam-password"})
	sam := e.client()
	e.call(sam, "POST", "/session", credentials{"Sam", "sam-password"})
	_, list := e.call(admin, "GET", "/listeners", nil)
	for _, l := range list["listeners"].([]any) {
		if m := l.(map[string]any); m["name"] == "Sam" {
			e.call(admin, "PUT", "/listeners/"+m["id"].(string)+"/import", map[string]any{"mayImport": true})
		}
	}
	if _, list := e.call(sam, "GET", "/imports", nil); len(list["imports"].([]any)) != 0 {
		t.Fatalf("Sam sees Kid's Import: %v", list)
	}
	if code, _ := e.call(sam, "GET", "/imports/"+id, nil); code != 404 {
		t.Fatalf("Sam reads Kid's Import: %d", code)
	}

	// metube finishes: one Track came through, one didn't. The Library is
	// scanned and the Import links to the new Audiobook.
	fake.finish()
	if err := im.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, imp = e.call(kid, "GET", "/imports/"+id, nil)
	if imp["status"] != "done" || imp["done"] != 1.0 || imp["failed"] != 1.0 || imp["audiobookId"] == nil ||
		!strings.Contains(imp["error"].(string), "Video unavailable") {
		t.Fatalf("done: %v", imp)
	}
	if code, book := e.call(kid, "GET", "/audiobooks/"+imp["audiobookId"].(string), nil); code != 200 || book["title"] == "" {
		t.Fatalf("the imported Audiobook: %d %v", code, book)
	}

	// Importing it again goes into a new folder rather than mixing the two.
	_, again := e.call(kid, "POST", "/imports", map[string]any{"url": link, "libraryId": kids})
	waitStatus(t, e, kid, again["id"].(string), "downloading")
	fake.mu.Lock()
	added = fake.added[1]
	fake.mu.Unlock()
	if added["folder"] != "Kids/Bedtime Stories (2)" {
		t.Fatalf("second import folder: %v", added["folder"])
	}

	// Without metube, Playlist Import is off for everyone.
	s.Importer = nil
	if _, me := e.call(admin, "GET", "/me", nil); me["playlistImport"] != false {
		t.Fatalf("/me without metube: %v", me)
	}
	if code, _ := e.call(admin, "GET", "/imports", nil); code != 404 {
		t.Fatalf("imports without metube: %d", code)
	}
}

func TestPlaylistImportMetubeDown(t *testing.T) {
	s, root := newTestAPI(t)
	s.Importer = &importer.Importer{Metube: &importer.Client{Base: "http://127.0.0.1:1"}, Store: s.Store, Root: root}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}
	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	_, body := e.call(admin, "GET", "/libraries", nil)
	lib := body["libraries"].([]any)[0].(map[string]any)["id"].(string)
	_, imp := e.call(admin, "POST", "/imports", map[string]any{"url": "https://www.youtube.com/playlist?list=PLx", "libraryId": lib})
	imp = waitStatus(t, e, admin, imp["id"].(string), "failed")
	if !strings.Contains(imp["error"].(string), "metube could not be reached") {
		t.Fatalf("failed: %v", imp)
	}
}

func waitStatus(t *testing.T, e *authEnv, c *http.Client, id, want string) map[string]any {
	t.Helper()
	var imp map[string]any
	for start := time.Now(); time.Since(start) < 10*time.Second; time.Sleep(20 * time.Millisecond) {
		_, imp = e.call(c, "GET", "/imports/"+id, nil)
		if imp["status"] == want {
			return imp
		}
	}
	t.Fatalf("Import never got to %s: %v", want, imp)
	return nil
}

// A single video, a link with a video and its playlist, and a link that
// isn't YouTube (ADR 0012).
func TestVideoImportKinds(t *testing.T) {
	s, root := newTestAPI(t)
	fake := &fakeMetube{t: t, root: root}
	mt := httptest.NewServer(fake)
	t.Cleanup(mt.Close)
	s.Importer = &importer.Importer{Metube: &importer.Client{Base: mt.URL}, Store: s.Store, Root: root}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}
	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	_, body := e.call(admin, "GET", "/libraries", nil)
	lib := body["libraries"].([]any)[0].(map[string]any)["id"].(string)
	const watch = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	lastAdded := func() map[string]any {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return fake.added[len(fake.added)-1]
	}

	code, imp := e.call(admin, "POST", "/imports", map[string]any{"url": "https://youtu.be/dQw4w9WgXcQ", "libraryId": lib})
	if code != 202 || imp["kind"] != "video" || imp["url"] != watch {
		t.Fatalf("video: %d %v", code, imp)
	}
	imp = waitStatus(t, e, admin, imp["id"].(string), "downloading")
	if imp["total"] != 1.0 || imp["title"] != "" {
		t.Fatalf("video downloading: %v", imp)
	}
	if a := lastAdded(); a["url"] != watch || !strings.HasSuffix(a["folder"].(string), "/YouTube video dQw4w9WgXcQ") {
		t.Fatalf("video sent to metube: %v", a)
	}

	both := watch + "&list=PLbedtime"
	code, body = e.call(admin, "POST", "/imports", map[string]any{"url": both, "libraryId": lib})
	if code != 400 || body["error"].(map[string]any)["code"] != "choose_kind" {
		t.Fatalf("both without kind: %d %v", code, body)
	}
	code, imp = e.call(admin, "POST", "/imports", map[string]any{"url": both, "libraryId": lib, "kind": "playlist"})
	if code != 202 || imp["kind"] != "playlist" || imp["url"] != "https://www.youtube.com/playlist?list=PLbedtime" {
		t.Fatalf("both as playlist: %d %v", code, imp)
	}
	waitStatus(t, e, admin, imp["id"].(string), "downloading")
	code, imp = e.call(admin, "POST", "/imports", map[string]any{"url": both, "libraryId": lib, "kind": "video"})
	if code != 202 || imp["kind"] != "video" || imp["url"] != watch {
		t.Fatalf("both as video: %d %v", code, imp)
	}
	waitStatus(t, e, admin, imp["id"].(string), "downloading")

	for _, c := range []struct{ url, kind string }{{"https://vimeo.com/1", ""}, {watch, "playlist"}, {watch, "album"}} {
		code, body = e.call(admin, "POST", "/imports", map[string]any{"url": c.url, "libraryId": lib, "kind": c.kind})
		if code != 400 || body["error"].(map[string]any)["code"] != "invalid" {
			t.Fatalf("%s as %q: %d %v", c.url, c.kind, code, body)
		}
	}
}

// The list shows the five newest Imports plus any still running, and a
// Listener can click finished ones away without hiding them from others.
func TestImportListTrimAndDismiss(t *testing.T) {
	s, root := newTestAPI(t)
	s.Importer = &importer.Importer{Metube: &importer.Client{Base: "http://127.0.0.1:1"}, Store: s.Store, Root: root}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	e := &authEnv{t: t, srv: srv, db: s.Store}
	admin := e.client()
	e.call(admin, "POST", "/setup", credentials{"Rudy", "correct horse"})
	_, kidBody := e.call(admin, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	kidID := kidBody["id"].(string)
	e.call(admin, "PUT", "/listeners/"+kidID+"/import", map[string]any{"mayImport": true})
	kid := e.client()
	e.call(kid, "POST", "/session", credentials{"Kid", "kid-password"})

	ctx := context.Background()
	start := time.Now().Add(-time.Hour)
	var ids []string // oldest first
	for n := 0; n < 7; n++ {
		imp, err := s.Store.CreateImport(ctx, kidID, "lib", store.ImportVideo, "https://youtu.be/x", start.Add(time.Duration(n)*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if n > 0 { // the oldest one is still running
			imp.Status = store.ImportDone
			if err := s.Store.SaveImport(ctx, imp); err != nil {
				t.Fatal(err)
			}
		}
		ids = append(ids, imp.ID)
	}
	list := func(c *http.Client) []string {
		_, body := e.call(c, "GET", "/imports", nil)
		var out []string
		for _, i := range body["imports"].([]any) {
			out = append(out, i.(map[string]any)["id"].(string))
		}
		return out
	}
	want := func(c *http.Client, idx ...int) {
		t.Helper()
		var w []string
		for _, n := range idx {
			w = append(w, ids[n])
		}
		if got := list(c); strings.Join(got, ",") != strings.Join(w, ",") {
			t.Fatalf("list = %v, want %v", got, w)
		}
	}

	// Five newest, plus the old one that is still running.
	want(kid, 6, 5, 4, 3, 2, 0)

	if code, _ := e.call(kid, "POST", "/imports/"+ids[0]+"/dismiss", nil); code != 409 {
		t.Fatalf("dismiss a running Import: %d", code)
	}
	if code, _ := e.call(kid, "POST", "/imports/"+ids[6]+"/dismiss", nil); code != 204 {
		t.Fatalf("dismiss: %d", code)
	}
	want(kid, 5, 4, 3, 2, 1, 0)
	// The Admin still sees it, and their own dismissal doesn't touch Kid's list.
	want(admin, 6, 5, 4, 3, 2, 0)
	e.call(admin, "POST", "/imports/"+ids[5]+"/dismiss", nil)
	want(admin, 6, 4, 3, 2, 1, 0)
	want(kid, 5, 4, 3, 2, 1, 0)

	// Someone else's Import can't be dismissed by a Listener who can't see it.
	e.call(admin, "POST", "/listeners", map[string]any{"name": "Sam", "password": "sam-password"})
	_, ls := e.call(admin, "GET", "/listeners", nil)
	for _, l := range ls["listeners"].([]any) {
		if m := l.(map[string]any); m["name"] == "Sam" {
			e.call(admin, "PUT", "/listeners/"+m["id"].(string)+"/import", map[string]any{"mayImport": true})
		}
	}
	sam := e.client()
	e.call(sam, "POST", "/session", credentials{"Sam", "sam-password"})
	if code, _ := e.call(sam, "POST", "/imports/"+ids[4]+"/dismiss", nil); code != 404 {
		t.Fatalf("Sam dismisses Kid's Import: %d", code)
	}
}

package importer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

type fakeMetube struct {
	mu      sync.Mutex
	browsed []string
	added   [][2]string // url, folder
	history []Item
}

func (f *fakeMetube) Browse(_ context.Context, url string) (Playlist, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.browsed = append(f.browsed, url)
	return Playlist{Title: "A playlist", Entries: 3}, nil
}

func (f *fakeMetube) Add(_ context.Context, url, folder string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.added = append(f.added, [2]string{url, folder})
	return nil
}

func (f *fakeMetube) History(context.Context) ([]Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Item(nil), f.history...), nil
}

type fakeTitles struct {
	title string
	err   error
}

func (f fakeTitles) VideoTitle(context.Context, string) (string, error) { return f.title, f.err }

const watchURL = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"

func newVideoImporter(t *testing.T, titles VideoTitles) (*Importer, *fakeMetube, library.Library, string) {
	t.Helper()
	root := t.TempDir()
	lib := library.Library{ID: "lib1", Name: "Books", Path: filepath.Join(root, "Books")}
	if err := os.MkdirAll(lib.Path, 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(filepath.Join(t.TempDir(), "auboo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.ReplaceLibrary(context.Background(), lib, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	l, err := s.CreateListener(context.Background(), "Rudy", "x", true)
	if err != nil {
		t.Fatal(err)
	}
	m := &fakeMetube{}
	return &Importer{Metube: m, Store: s, Root: root, Titles: titles}, m, lib, l.ID
}

// waitFor polls the stored Import until it leaves the starting state.
func waitFor(t *testing.T, im *Importer, id string) store.Import {
	t.Helper()
	for i := 0; i < 200; i++ {
		imp, err := im.Store.Import(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if imp.Status != store.ImportStarting {
			return imp
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("import never left starting")
	return store.Import{}
}

func TestVideoImportUsesVideoTitle(t *testing.T) {
	im, m, lib, who := newVideoImporter(t, fakeTitles{title: "Dune, Part 1"})
	imp, err := im.Start(context.Background(), who, lib, KindVideo, watchURL)
	if err != nil {
		t.Fatal(err)
	}
	got := waitFor(t, im, imp.ID)
	if got.Kind != KindVideo || got.Folder != "Dune, Part 1" || got.Total != 1 || got.Status != store.ImportDownloading {
		t.Fatalf("import = %+v", got)
	}
	if len(m.browsed) != 0 {
		t.Errorf("browsed %v; a video must not be browsed", m.browsed)
	}
	if len(m.added) != 1 || m.added[0] != [2]string{watchURL, "Books/Dune, Part 1"} {
		t.Errorf("added %v", m.added)
	}
}

func TestVideoImportWithoutTitle(t *testing.T) {
	im, _, lib, who := newVideoImporter(t, fakeTitles{err: errors.New("offline")})
	imp, _ := im.Start(context.Background(), who, lib, KindVideo, watchURL)
	got := waitFor(t, im, imp.ID)
	if got.Folder != "YouTube video dQw4w9WgXcQ" || got.Status != store.ImportDownloading {
		t.Fatalf("import = %+v", got)
	}
}

func TestSameVideoTwiceGetsSecondFolder(t *testing.T) {
	im, _, lib, who := newVideoImporter(t, fakeTitles{title: "Dune, Part 1"})
	a, _ := im.Start(context.Background(), who, lib, KindVideo, watchURL)
	first := waitFor(t, im, a.ID)
	b, _ := im.Start(context.Background(), who, lib, KindVideo, watchURL)
	second := waitFor(t, im, b.ID)
	if first.Folder != "Dune, Part 1" || second.Folder != "Dune, Part 1 (2)" {
		t.Fatalf("folders %q and %q", first.Folder, second.Folder)
	}
}

func TestVideoImportFinishes(t *testing.T) {
	im, m, lib, who := newVideoImporter(t, fakeTitles{title: "Dune, Part 1"})
	imp, _ := im.Start(context.Background(), who, lib, KindVideo, watchURL)
	waitFor(t, im, imp.ID)
	m.history = []Item{{URL: watchURL, Folder: "Books/Dune, Part 1", Status: "finished"}}
	if err := im.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := im.Store.Import(context.Background(), imp.ID)
	if got.Status != store.ImportDone || got.Done != 1 || got.Error != "" {
		t.Fatalf("import = %+v", got)
	}
}

func TestOEmbedTitle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("url") != watchURL || r.URL.Query().Get("format") != "json" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"title": "Dune, Part 1"})
	}))
	defer srv.Close()
	got, err := (&OEmbed{Base: srv.URL}).VideoTitle(context.Background(), watchURL)
	if err != nil || got != "Dune, Part 1" {
		t.Fatalf("VideoTitle = %q, %v", got, err)
	}
	srv404 := httptest.NewServer(http.NotFoundHandler())
	defer srv404.Close()
	if _, err := (&OEmbed{Base: srv404.URL}).VideoTitle(context.Background(), watchURL); err == nil {
		t.Fatal("want an error for a 404")
	}
}

func TestAddAsksForTags(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer srv.Close()
	if err := (&Client{Base: srv.URL}).Add(context.Background(), watchURL, "Books/x"); err != nil {
		t.Fatal(err)
	}
	if body["audio_tags"] != "with_cover" {
		t.Fatalf("add body = %v; want audio_tags with_cover", body)
	}
}

// metube keeps one queue entry per URL: adding a video that is still
// downloading queues nothing, so the Import must fail with a clear reason.
func TestAddAlreadyQueuedIsRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok","msg":"Already in queue: Dune, Part 1"}`))
	}))
	defer srv.Close()
	err := (&Client{Base: srv.URL}).Add(context.Background(), watchURL, "Books/x")
	if !IsRefused(err) || !strings.Contains(err.Error(), "already being downloaded") {
		t.Fatalf("Add = %v; want a refusal that says it is already being downloaded", err)
	}
}

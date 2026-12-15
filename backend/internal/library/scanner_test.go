package library

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/probe"
)

type countingProber struct {
	mu    sync.Mutex
	calls int
}

func (p *countingProber) Probe(context.Context, string) (probe.Result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return probe.Result{DurationSeconds: 1, Codec: "mp3", Tags: map[string]string{}}, nil
}

type memStore struct {
	mu    sync.Mutex
	cache map[string]probe.Result
	books map[string][]Audiobook
	kept  []string
	calls []string // ReplaceLibrary and KeepLibraries, in order
}

func (m *memStore) GetProbe(_ context.Context, path string, size, mtime int64) (probe.Result, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.cache[path]
	return r, ok, nil
}

func (m *memStore) PutProbe(_ context.Context, path string, size, mtime int64, r probe.Result) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cache[path] = r
	return nil
}

func (m *memStore) ReplaceLibrary(_ context.Context, lib Library, books []Audiobook, _ time.Time) error {
	m.books[lib.Name] = books
	m.calls = append(m.calls, "replace "+lib.Name)
	return nil
}

func (m *memStore) KeepLibraries(_ context.Context, ids []string) error {
	m.kept = ids
	m.calls = append(m.calls, fmt.Sprintf("keep %d", len(ids)))
	return nil
}

func TestScanUsesProbeCache(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "Fiction/A/1.mp3", "Fiction/A/2.mp3", "Fiction/B.m4b", "Kids/C/1.mp3", "notes.txt")
	p := &countingProber{}
	m := &memStore{cache: map[string]probe.Result{}, books: map[string][]Audiobook{}}
	s := &Scanner{Root: root, Prober: p, Cache: m, Sink: m}

	if err := s.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.calls != 4 || len(m.books["Fiction"]) != 2 || len(m.books["Kids"]) != 1 || len(m.kept) != 2 {
		t.Fatalf("first scan: calls=%d books=%v kept=%v", p.calls, m.books, m.kept)
	}
	if err := s.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.calls != 4 {
		t.Fatalf("unchanged files were probed again: %d calls", p.calls)
	}
	if err := s.ScanLibrary(context.Background(), "nope"); err != ErrUnknownLibrary {
		t.Fatalf("got %v", err)
	}
}

func TestRemovedLibraryIsForgottenBeforeScanning(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "Fiction/A/1.mp3", "Old/B/1.mp3")
	m := &memStore{cache: map[string]probe.Result{}, books: map[string][]Audiobook{}}
	s := &Scanner{Root: root, Prober: &countingProber{}, Cache: m, Sink: m}
	if err := s.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}

	// The Old folder goes away; the next Scan forgets it before scanning anything.
	if err := os.RemoveAll(filepath.Join(root, "Old")); err != nil {
		t.Fatal(err)
	}
	m.calls = nil
	if err := s.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(m.calls, ", "); got != "keep 1, replace Fiction, keep 1" {
		t.Fatalf("ScanAll calls: %s", got)
	}

	// Rescan of one Library forgets removed ones too.
	touch(t, root, "Gone/C/1.mp3")
	if err := s.Prune(context.Background()); err != nil || len(m.kept) != 2 {
		t.Fatalf("prune: err=%v kept=%v", err, m.kept)
	}
	if err := os.RemoveAll(filepath.Join(root, "Gone")); err != nil {
		t.Fatal(err)
	}
	m.calls = nil
	if err := s.ScanLibrary(context.Background(), ID("Fiction")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(m.calls, ", "); got != "keep 1, replace Fiction" {
		t.Fatalf("ScanLibrary calls: %s", got)
	}
}

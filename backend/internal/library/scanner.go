package library

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/probe"
)

// ProbeCache remembers probe results so unchanged files are not read again.
type ProbeCache interface {
	GetProbe(ctx context.Context, path string, size, mtime int64) (probe.Result, bool, error)
	PutProbe(ctx context.Context, path string, size, mtime int64, r probe.Result) error
}

// Sink receives the result of a Scan.
type Sink interface {
	// ReplaceLibrary stores a Library and all its Audiobooks, replacing what was there.
	ReplaceLibrary(ctx context.Context, lib Library, books []Audiobook, scannedAt time.Time) error
	// KeepLibraries removes every Library whose id is not listed.
	KeepLibraries(ctx context.Context, ids []string) error
}

// Scanner keeps the Library index in step with the Library Folders.
type Scanner struct {
	Root    string // the mounted library directory
	Prober  probe.Prober
	Cache   ProbeCache
	Sink    Sink
	Log     *slog.Logger
	Workers int // parallel ffprobe runs; 0 means one per CPU

	mu       sync.Mutex
	scanning map[string]bool
}

// ErrUnknownLibrary is returned for a Library id with no Library Folder.
var ErrUnknownLibrary = errors.New("unknown library")

// Libraries lists the Library Folders: the top-level folders of Root.
func (s *Scanner) Libraries() ([]Library, error) {
	entries, err := os.ReadDir(s.Root)
	if err != nil {
		return nil, err
	}
	var libs []Library
	for _, e := range entries {
		if ignored(e.Name()) {
			continue
		}
		abs := filepath.Join(s.Root, e.Name())
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			continue
		}
		libs = append(libs, Library{ID: ID(e.Name()), Name: e.Name(), Path: abs})
	}
	sort.Slice(libs, func(i, j int) bool { return naturalLess(libs[i].Name, libs[j].Name) })
	return libs, nil
}

// IsScanning reports whether a Scan of the Library is running.
func (s *Scanner) IsScanning(libraryID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scanning[libraryID]
}

// ScanAll scans every Library and forgets Libraries whose folder is gone.
// It forgets them first, so they disappear at once rather than after a long
// Scan, and again at the end for folders removed while it ran.
func (s *Scanner) ScanAll(ctx context.Context) error {
	libs, err := s.Libraries()
	if err != nil {
		return err
	}
	var errs []error
	if err := s.keep(ctx, libs); err != nil {
		errs = append(errs, err)
	}
	for _, lib := range libs {
		if err := s.scan(ctx, lib); err != nil {
			errs = append(errs, err)
		}
	}
	if err := s.Prune(ctx); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Prune forgets Libraries whose folder is gone, without scanning.
func (s *Scanner) Prune(ctx context.Context) error {
	libs, err := s.Libraries()
	if err != nil {
		return err
	}
	return s.keep(ctx, libs)
}

func (s *Scanner) keep(ctx context.Context, libs []Library) error {
	ids := make([]string, len(libs))
	for i, lib := range libs {
		ids[i] = lib.ID
	}
	return s.Sink.KeepLibraries(ctx, ids)
}

// ScanLibrary scans one Library, after forgetting Libraries whose folder is gone.
func (s *Scanner) ScanLibrary(ctx context.Context, id string) error {
	libs, err := s.Libraries()
	if err != nil {
		return err
	}
	if err := s.keep(ctx, libs); err != nil {
		return err
	}
	for _, lib := range libs {
		if lib.ID == id {
			return s.scan(ctx, lib)
		}
	}
	return ErrUnknownLibrary
}

func (s *Scanner) scan(ctx context.Context, lib Library) error {
	s.mu.Lock()
	if s.scanning == nil {
		s.scanning = map[string]bool{}
	}
	if s.scanning[lib.ID] {
		s.mu.Unlock()
		return nil // the running Scan will pick up the same files
	}
	s.scanning[lib.ID] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.scanning, lib.ID)
		s.mu.Unlock()
	}()

	start := time.Now()
	cands, err := findCandidates(lib.Path)
	if err != nil {
		return fmt.Errorf("scan %s: %w", lib.Name, err)
	}
	probed := s.probeAll(ctx, lib, cands)
	if err := ctx.Err(); err != nil {
		return err
	}

	books := make([]Audiobook, 0, len(cands))
	for _, c := range cands {
		var files []fileInfo
		for _, f := range c.files {
			if fi, ok := probed[f]; ok {
				files = append(files, fi)
			}
		}
		if len(files) == 0 {
			continue // nothing readable
		}
		books = append(books, build(lib, c, files))
	}
	if err := s.Sink.ReplaceLibrary(ctx, lib, books, time.Now()); err != nil {
		return fmt.Errorf("store %s: %w", lib.Name, err)
	}
	s.logger().Info("scan finished", "library", lib.Name, "audiobooks", len(books), "took", time.Since(start).Round(time.Millisecond))
	return nil
}

// probeAll reads every audio file, using the cache for unchanged files.
// Files that can't be read are logged and left out.
func (s *Scanner) probeAll(ctx context.Context, lib Library, cands []candidate) map[string]fileInfo {
	jobs := make(chan string)
	var mu sync.Mutex
	out := map[string]fileInfo{}
	workers := s.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for rel := range jobs {
				fi, err := s.probeOne(ctx, lib, rel)
				if err != nil {
					s.logger().Warn("skipping unreadable file", "library", lib.Name, "file", rel, "err", err)
					continue
				}
				mu.Lock()
				out[rel] = fi
				mu.Unlock()
			}
		}()
	}
	for _, c := range cands {
		for _, f := range c.files {
			select {
			case jobs <- f:
			case <-ctx.Done():
			}
		}
	}
	close(jobs)
	wg.Wait()
	return out
}

func (s *Scanner) probeOne(ctx context.Context, lib Library, rel string) (fileInfo, error) {
	abs := filepath.Join(lib.Path, rel)
	info, err := os.Stat(abs)
	if err != nil {
		return fileInfo{}, err
	}
	key := filepath.Join(lib.Name, rel)
	size, mtime := info.Size(), info.ModTime().UnixNano()
	if r, ok, err := s.Cache.GetProbe(ctx, key, size, mtime); err == nil && ok {
		return fileInfo{relPath: rel, size: size, probe: r}, nil
	}
	r, err := s.Prober.Probe(ctx, abs)
	if err != nil {
		return fileInfo{}, err
	}
	if err := s.Cache.PutProbe(ctx, key, size, mtime, r); err != nil {
		s.logger().Warn("probe cache write failed", "err", err)
	}
	return fileInfo{relPath: rel, size: size, probe: r}, nil
}

// Run scans everything now and then every interval, until ctx ends.
// An interval of 0 scans only once.
func (s *Scanner) Run(ctx context.Context, interval time.Duration) {
	for {
		if err := s.ScanAll(ctx); err != nil && ctx.Err() == nil {
			s.logger().Error("scan failed", "err", err)
		}
		if interval <= 0 {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (s *Scanner) logger() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

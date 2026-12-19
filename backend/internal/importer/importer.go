// Package importer turns YouTube videos and playlists into Audiobooks
// through metube (YouTube Import, ADR 0008, ADR 0009 and ADR 0012).
package importer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// Importer runs YouTube Imports: it hands each video or playlist to metube,
// follows the downloads and scans the Library when they are done.
type Importer struct {
	Metube Metube
	// Titles names the folder of a single video; nil, or a failed lookup,
	// gives "YouTube video <id>".
	Titles VideoTitles
	Store  *store.Store
	// Root is the folder that holds the Library Folders, as the service sees it.
	Root string
	// Scan rescans one Library; Scanning reports whether one is running.
	Scan     func(ctx context.Context, libraryID string) error
	Scanning func(libraryID string) bool
	Log      *slog.Logger
	// Poll is how often metube is asked for progress; 0 means 3 s.
	Poll time.Duration
	// Now returns the current time; nil means time.Now.
	Now func() time.Time

	mu       sync.Mutex
	progress map[string]float64 // import id → 0..1, while downloading
	wake     chan struct{}
}

func (im *Importer) now() time.Time {
	if im.Now != nil {
		return im.Now()
	}
	return time.Now()
}

func (im *Importer) logger() *slog.Logger {
	if im.Log != nil {
		return im.Log
	}
	return slog.Default()
}

// Start begins a YouTube Import of a kind and its plain URL, as Resolve
// gives them, into a Library. It returns at once; the work goes on in the
// background under ctx.
func (im *Importer) Start(ctx context.Context, listenerID string, lib library.Library, kind, url string) (store.Import, error) {
	imp, err := im.Store.CreateImport(ctx, listenerID, lib.ID, kind, url, im.now())
	if err != nil {
		return imp, err
	}
	go im.begin(ctx, imp, lib)
	return imp, nil
}

// begin reads the title, picks the Audiobook folder and hands the video or
// playlist to metube.
func (im *Importer) begin(ctx context.Context, imp store.Import, lib library.Library) {
	fallback := "YouTube playlist "
	if imp.Kind == store.ImportVideo {
		l, _ := ParseLink(imp.URL)
		fallback = "YouTube video " + l.VideoID
		imp.Total = 1
		if im.Titles != nil {
			title, err := im.Titles.VideoTitle(ctx, imp.URL)
			if err != nil {
				im.logger().Info("video title lookup failed", "url", imp.URL, "err", err)
			}
			imp.Title = title
		}
	} else {
		pl, err := im.Metube.Browse(ctx, imp.URL)
		if err != nil {
			im.fail(ctx, imp, err)
			return
		}
		imp.Title, imp.Total = pl.Title, pl.Entries
	}
	folder, err := im.reserveFolder(ctx, &imp, lib, fallback)
	if err != nil {
		im.fail(ctx, imp, err)
		return
	}
	// metube's audio download directory is the folder that holds the Library Folders.
	if err := im.Metube.Add(ctx, imp.URL, lib.Name+"/"+folder); err != nil {
		im.fail(ctx, imp, err)
		return
	}
	imp.Status = store.ImportDownloading
	if err := im.Store.SaveImport(ctx, imp); err != nil {
		im.logger().Error("save import", "err", err)
	}
	im.logger().Info("youtube import started", "kind", imp.Kind, "title", imp.Title, "library", lib.Name, "folder", folder, "tracks", imp.Total)
	im.poke()
}

// reserveFolder picks a folder name from the title that is not yet
// used in the Library Folder, nor by another running Import, and saves it.
func (im *Importer) reserveFolder(ctx context.Context, imp *store.Import, lib library.Library, fallback string) (string, error) {
	im.mu.Lock()
	defer im.mu.Unlock()
	active, err := im.Store.ActiveImports(ctx)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	for _, a := range active {
		if a.LibraryID == lib.ID && a.ID != imp.ID {
			taken[strings.ToLower(a.Folder)] = true
		}
	}
	base := FolderName(imp.Title, fallback)
	name := base
	for n := 2; ; n++ {
		_, err := os.Lstat(filepath.Join(im.Root, lib.Name, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("the service can't look inside the Library Folder %q: %w", lib.Name, err)
		}
		if !taken[strings.ToLower(name)] && err != nil {
			break
		}
		if n > 999 {
			return "", fmt.Errorf("no free folder name for %q", base)
		}
		name = fmt.Sprintf("%s (%d)", base, n)
	}
	imp.Folder = name
	return name, im.Store.SaveImport(ctx, *imp)
}

// FolderName turns a title into a safe folder name. An empty name, or one
// that starts with @, gets fallback put in front.
func FolderName(title, fallback string) string {
	var b strings.Builder
	for _, r := range title {
		switch {
		case strings.ContainsRune(`/\:*?"<>|`, r), unicode.IsControl(r):
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	name := strings.Join(strings.Fields(b.String()), " ")
	if r := []rune(name); len(r) > 100 {
		name = strings.TrimSpace(string(r[:100]))
	}
	name = strings.Trim(name, ". ")
	if name == "" || name[0] == '@' {
		name = fallback + strings.TrimLeft(name, "@")
		name = strings.TrimSpace(name)
	}
	return name
}

func (im *Importer) fail(ctx context.Context, imp store.Import, err error) {
	msg := FailureMessage(err)
	if !IsRefused(err) {
		im.logger().Error("youtube import failed", "url", imp.URL, "err", err)
	}
	now := im.now().UTC().Truncate(time.Second)
	imp.Status, imp.Error, imp.FinishedAt = store.ImportFailed, msg, &now
	if err := im.Store.SaveImport(context.WithoutCancel(ctx), imp); err != nil {
		im.logger().Error("save import", "err", err)
	}
}

// FailureMessage is what the Import page shows for err: metube's own refusal,
// metube being unreachable or slow, metube answering with an error, or a
// problem on the service's side. Only the first two used to be told apart,
// so every other failure read as "metube could not be reached".
func FailureMessage(err error) string {
	if IsRefused(err) {
		return err.Error()
	}
	var me *MetubeError
	if !errors.As(err, &me) {
		return "The import could not start: " + err.Error()
	}
	var ne net.Error
	switch {
	case errors.As(me.Err, &ne) && ne.Timeout():
		return "metube did not answer in time. Is it overloaded or stuck? Check its log."
	case me.Unreachable:
		return "metube could not be reached. Is it running? (" + me.Err.Error() + ")"
	default:
		msg := me.Err.Error()
		if r := []rune(msg); len(r) > 300 {
			msg = string(r[:300]) + "…"
		}
		return "metube answered with an error: " + msg
	}
}

// Progress returns how far a downloading Import is, from 0 to 1.
func (im *Importer) Progress(id string) float64 {
	im.mu.Lock()
	defer im.mu.Unlock()
	return im.progress[id]
}

func (im *Importer) poke() {
	im.mu.Lock()
	w := im.wake
	im.mu.Unlock()
	if w != nil {
		select {
		case w <- struct{}{}:
		default:
		}
	}
}

// Run follows running Imports until ctx ends. Imports that were still
// starting when the service stopped are marked failed, since metube may
// not have them.
func (im *Importer) Run(ctx context.Context) {
	im.mu.Lock()
	im.wake = make(chan struct{}, 1)
	wake := im.wake
	im.mu.Unlock()
	if active, err := im.Store.ActiveImports(ctx); err == nil {
		for _, a := range active {
			if a.Status == store.ImportStarting {
				im.fail(ctx, a, &RefusedError{Msg: "The service restarted before this import began. Please start it again."})
			}
		}
	}
	poll := im.Poll
	if poll <= 0 {
		poll = 3 * time.Second
	}
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		if err := im.Check(ctx); err != nil && ctx.Err() == nil {
			im.logger().Warn("checking youtube imports", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-wake:
		}
	}
}

// Check asks metube once how the downloading Imports are doing, and finishes
// the ones it is done with.
func (im *Importer) Check(ctx context.Context) error {
	active, err := im.Store.ActiveImports(ctx)
	if err != nil {
		return err
	}
	var downloading []store.Import
	for _, a := range active {
		if a.Status == store.ImportDownloading {
			downloading = append(downloading, a)
		}
	}
	if len(downloading) == 0 {
		return nil
	}
	items, err := im.Metube.History(ctx)
	if err != nil {
		return err
	}
	libs := map[string]string{} // id → Library Folder name
	for _, imp := range downloading {
		name, err := im.Store.LibraryName(ctx, imp.LibraryID)
		if err != nil {
			im.fail(ctx, imp, &RefusedError{Msg: "The Library is gone."})
			continue
		}
		libs[imp.ID] = name
	}
	for _, imp := range downloading {
		lib, ok := libs[imp.ID]
		if !ok {
			continue
		}
		folder := lib + "/" + imp.Folder
		var done, failed, running int
		var share float64
		firstErr := ""
		for _, it := range items {
			if it.Folder != folder {
				continue
			}
			switch {
			case it.Status == "finished":
				done++
			case it.Status == "error":
				failed++
				if firstErr == "" {
					firstErr = it.Msg
				}
			default:
				running++
				share += it.Percent / 100
			}
		}
		total := done + failed + running
		if total > imp.Total {
			imp.Total = total
		}
		changed := done != imp.Done || failed != imp.Failed
		imp.Done, imp.Failed = done, failed
		im.mu.Lock()
		if im.progress == nil {
			im.progress = map[string]float64{}
		}
		if imp.Total > 0 {
			im.progress[imp.ID] = (float64(done+failed) + share) / float64(imp.Total)
		}
		im.mu.Unlock()
		if running > 0 {
			if changed {
				if err := im.Store.SaveImport(ctx, imp); err != nil {
					return err
				}
			}
			continue
		}
		im.finish(ctx, imp, firstErr)
	}
	return nil
}

// finish scans the Library so the Audiobook appears, then marks the Import
// done, or failed when no Track came through.
func (im *Importer) finish(ctx context.Context, imp store.Import, firstErr string) {
	im.mu.Lock()
	delete(im.progress, imp.ID)
	im.mu.Unlock()
	if imp.Done == 0 {
		msg := "No Track could be downloaded."
		if firstErr != "" {
			msg += " metube said: " + firstErr
		}
		if imp.Failed == 0 {
			msg = "metube no longer knows this import; it may have been removed there."
		}
		im.fail(ctx, imp, &RefusedError{Msg: msg})
		return
	}
	if im.Scan != nil {
		// A Scan that is already running may have listed the folder before
		// the last Track arrived, so wait for it and scan again.
		for im.Scanning != nil && im.Scanning(imp.LibraryID) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
		if err := im.Scan(ctx, imp.LibraryID); err != nil {
			im.logger().Error("scan after youtube import", "err", err)
		}
	}
	now := im.now().UTC().Truncate(time.Second)
	imp.Status, imp.FinishedAt = store.ImportDone, &now
	if imp.Failed > 0 {
		imp.Error = fmt.Sprintf("%d of %d Tracks could not be downloaded.", imp.Failed, imp.Done+imp.Failed)
		if firstErr != "" {
			imp.Error += " metube said: " + firstErr
		}
	}
	if err := im.Store.SaveImport(ctx, imp); err != nil {
		im.logger().Error("save import", "err", err)
	}
	im.logger().Info("youtube import done", "title", imp.Title, "tracks", imp.Done, "failed", imp.Failed)
}

// AudiobookID is the id the Scan gives the Audiobook of a finished Import.
func AudiobookID(imp store.Import) string {
	return library.ID(imp.LibraryID, imp.Folder)
}

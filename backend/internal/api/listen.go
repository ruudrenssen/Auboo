package api

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/library"
)

// Transcoder limits how many ffmpeg transcodes run at once, so a small
// device such as a Raspberry Pi is not overloaded.
type Transcoder struct {
	Bin   string // ffmpeg executable; empty means "ffmpeg" on PATH
	slots chan struct{}
}

// NewTranscoder allows up to n transcodes at a time.
func NewTranscoder(n int) *Transcoder {
	if n < 1 {
		n = 1
	}
	return &Transcoder{slots: make(chan struct{}, n)}
}

var defaultTranscoder = NewTranscoder(2)

var transcodeFormats = map[string]struct {
	codec, muxer, mime string
}{
	"aac": {"aac", "adts", "audio/aac"},
	"mp3": {"libmp3lame", "mp3", "audio/mpeg"},
}

var bitrates = map[int]bool{32: true, 64: true, 96: true, 128: true}

func (s *Server) streamTrack(w http.ResponseWriter, r *http.Request) {
	_, t, path, ok := s.loadTrack(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	format := q.Get("format")
	if format == "" || format == "original" {
		serveFile(w, r, path, t.MimeType, "")
		return
	}
	f, ok := transcodeFormats[format]
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "format must be original, aac or mp3")
		return
	}
	bitrate := 64
	if v := q.Get("bitrate"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || !bitrates[n] {
			writeError(w, http.StatusBadRequest, "bad_request", "bitrate must be 32, 64, 96 or 128")
			return
		}
		bitrate = n
	}
	start := 0.0
	if v := q.Get("start"); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || n < 0 || n > t.DurationSeconds {
			writeError(w, http.StatusBadRequest, "bad_request", "start must be a position in seconds within the Track")
			return
		}
		start = n
	}
	s.transcode(w, r, path, f.codec, f.muxer, f.mime, bitrate, start)
}

// transcode pipes ffmpeg's output to the client. Seeking uses start, not Range.
func (s *Server) transcode(w http.ResponseWriter, r *http.Request, path, codec, muxer, mimeType string, bitrate int, start float64) {
	tc := s.Transcoder
	if tc == nil {
		tc = defaultTranscoder
	}
	select {
	case tc.slots <- struct{}{}:
		defer func() { <-tc.slots }()
	case <-r.Context().Done():
		return
	}

	bin := tc.Bin
	if bin == "" {
		bin = "ffmpeg"
	}
	args := []string{"-v", "error", "-nostdin"}
	if start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(start, 'f', 3, 64))
	}
	args = append(args, "-i", path, "-map", "0:a:0", "-vn", "-c:a", codec, "-b:a", strconv.Itoa(bitrate)+"k", "-f", muxer, "pipe:1")

	// The request context kills ffmpeg when the Player disconnects.
	cmd := exec.CommandContext(r.Context(), bin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.internalError(w, err)
		return
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Accept-Ranges", "none")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, copyErr := io.Copy(flushWriter{w}, stdout)
	waitErr := cmd.Wait()
	if r.Context().Err() == nil && (copyErr != nil || waitErr != nil) {
		s.logger().Error("transcode failed", "file", path, "err", fmt.Sprint(copyErr, waitErr), "ffmpeg", stderr.String())
	}
}

// flushWriter sends audio to the Player as soon as ffmpeg produces it.
type flushWriter struct{ w http.ResponseWriter }

func (f flushWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if fl, ok := f.w.(http.Flusher); ok {
		fl.Flush()
	}
	return n, err
}

func (s *Server) downloadTrack(w http.ResponseWriter, r *http.Request) {
	_, t, path, ok := s.loadTrack(w, r)
	if !ok {
		return
	}
	serveFile(w, r, path, t.MimeType, t.FileName)
}

func (s *Server) downloadAudiobook(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadAudiobook(w, r)
	if !ok {
		return
	}
	if len(b.Tracks) == 0 {
		writeError(w, http.StatusNotFound, "not_found", "This Audiobook has no Tracks")
		return
	}
	if len(b.Tracks) == 1 {
		t := b.Tracks[0]
		path, err := s.libraryPath(r.Context(), b.LibraryID, t.RelPath)
		if err != nil {
			s.internalError(w, err)
			return
		}
		serveFile(w, r, path, t.MimeType, safeName(b.Title)+strings.ToLower(filepath.Ext(t.FileName)))
		return
	}
	s.serveZip(w, r, b)
}

// serveZip streams all Tracks, and a Cover image file, as one zip. Audio is
// already compressed, so entries are stored, which keeps the CPU idle.
func (s *Server) serveZip(w http.ResponseWriter, r *http.Request, b library.Audiobook) {
	type entry struct{ src, name string }
	var entries []entry
	for _, t := range b.Tracks {
		src, err := s.libraryPath(r.Context(), b.LibraryID, t.RelPath)
		if err != nil {
			s.internalError(w, err)
			return
		}
		entries = append(entries, entry{src, zipName(b, t.RelPath)})
	}
	if b.Cover != nil && !b.Cover.Embedded {
		if src, err := s.libraryPath(r.Context(), b.LibraryID, b.Cover.RelPath); err == nil {
			entries = append(entries, entry{src, zipName(b, b.Cover.RelPath)})
		}
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", attachment(safeName(b.Title)+".zip"))
	zw := zip.NewWriter(w)
	for _, e := range entries {
		if err := addToZip(r.Context(), zw, e.src, e.name); err != nil {
			// Headers are sent; all we can do is stop and log.
			if r.Context().Err() == nil {
				s.logger().Error("zip download failed", "audiobook", b.ID, "file", e.src, "err", err)
			}
			return
		}
	}
	if err := zw.Close(); err != nil && r.Context().Err() == nil {
		s.logger().Error("zip download failed", "audiobook", b.ID, "err", err)
	}
}

func addToZip(ctx context.Context, zw *zip.Writer, src, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name, hdr.Method = name, zip.Store
	dst, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, f)
	return err
}

// zipName places a file inside a folder named after the Audiobook, keeping
// Disc Folders: "Dune/Disc 1/01.mp3".
func zipName(b library.Audiobook, rel string) string {
	inside := filepath.Base(rel)
	if b.RelPath != rel {
		if r, err := filepath.Rel(b.RelPath, rel); err == nil && !strings.HasPrefix(r, "..") {
			inside = r
		}
	}
	return safeName(b.Title) + "/" + filepath.ToSlash(inside)
}

// loadTrack finds the Track named in the path and its file.
func (s *Server) loadTrack(w http.ResponseWriter, r *http.Request) (library.Audiobook, library.Track, string, bool) {
	b, ok := s.loadAudiobook(w, r)
	if !ok {
		return b, library.Track{}, "", false
	}
	i, err := strconv.Atoi(r.PathValue("trackIndex"))
	if err != nil || i < 0 || i >= len(b.Tracks) {
		writeError(w, http.StatusNotFound, "not_found", "No such Track")
		return b, library.Track{}, "", false
	}
	t := b.Tracks[i]
	path, err := s.libraryPath(r.Context(), b.LibraryID, t.RelPath)
	if err != nil {
		s.internalError(w, err)
		return b, t, "", false
	}
	return b, t, path, true
}

// serveFile sends a file with Range support. A non-empty downloadName makes
// it a download instead of something to play.
func serveFile(w http.ResponseWriter, r *http.Request, path, mimeType, downloadName string) {
	f, err := os.Open(path)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "The file is no longer in the Library Folder; a rescan will fix the index")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "File not readable")
		return
	}
	if mimeType != "" {
		w.Header().Set("Content-Type", mimeType)
	}
	if downloadName != "" {
		w.Header().Set("Content-Disposition", attachment(downloadName))
	}
	http.ServeContent(w, r, "", info.ModTime().Truncate(time.Second), f)
}

func attachment(name string) string {
	return mime.FormatMediaType("attachment", map[string]string{"filename": name})
}

// safeName makes a title usable as a file or folder name on any system.
func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '_'
		}
		return r
	}, s)
	s = strings.Trim(strings.TrimSpace(s), ".")
	if s == "" {
		return "audiobook"
	}
	return s
}

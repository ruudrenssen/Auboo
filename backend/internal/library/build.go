package library

import (
	"crypto/sha1"
	"encoding/base32"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/ruudrenssen/auboo/backend/internal/probe"
)

// fileInfo is one audio file with what we know about it.
type fileInfo struct {
	relPath string
	size    int64
	probe   probe.Result
}

// ID derives a short, stable id from parts of a path, so ids survive rescans.
func ID(parts ...string) string {
	h := sha1.Sum([]byte(strings.Join(parts, "\x00")))
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(h[:10]))
}

// browserCodecs are codecs that common browsers play without transcoding.
var browserCodecs = map[string]bool{"mp3": true, "aac": true, "opus": true, "vorbis": true, "flac": true, "pcm_s16le": true}

// build turns a layout candidate and its probed files into an Audiobook.
func build(lib Library, c candidate, files []fileInfo) Audiobook {
	b := Audiobook{
		ID:        ID(lib.ID, c.relPath),
		LibraryID: lib.ID,
		RelPath:   c.relPath,
	}
	first := probe.Result{Tags: map[string]string{}}
	if len(files) > 0 {
		first = files[0].probe
	}
	tag := func(keys ...string) string {
		for _, k := range keys {
			if v := first.Tags[k]; v != "" {
				return v
			}
		}
		return ""
	}

	// Title: the album tag names the book across Tracks; a single file's own
	// title also works. Otherwise use the folder or file name.
	name := strings.TrimSuffix(filepath.Base(c.relPath), filepath.Ext(c.relPath))
	if len(files) == 1 && len(c.files) == 1 && c.relPath == c.files[0] {
		b.Title = tag("album", "title")
	} else {
		b.Title = tag("album")
	}
	if b.Title == "" {
		b.Title = cleanName(name)
	}

	b.Authors = splitPeople(tag("album_artist", "artist", "author"))
	b.Narrators = splitPeople(tag("narrator", "composer", "performer"))
	b.Description = tag("description", "comment", "synopsis")
	if y := yearRe.FindString(tag("date", "year", "originaldate")); y != "" {
		n, _ := strconv.Atoi(y)
		b.Year = &n
	}

	// Series: folder layout first, tags as fallback (ADR 0004). A parent
	// folder named after the Author is an author folder, not a Series.
	if c.seriesName != "" && !containsFold(b.Authors, c.seriesName) {
		b.SeriesName, b.SeriesPosition = c.seriesName, c.seriesPos
		if b.SeriesPosition == nil {
			b.SeriesPosition = parseFloat(tag("series-part", "mvin", "series_index"))
		}
	} else if s := tag("series", "mvnm", "grouping"); s != "" {
		b.SeriesName = s
		b.SeriesPosition = parseFloat(tag("series-part", "mvin", "series_index"))
	}

	if b.SeriesName != "" {
		b.SeriesID = ID(lib.ID, "series", strings.ToLower(b.SeriesName))
	}

	// Tracks and Chapters. A file's own chapter marks win; otherwise each
	// Track is one Chapter.
	for i, f := range files {
		ext := strings.ToLower(filepath.Ext(f.relPath))
		t := Track{
			Index:           i,
			RelPath:         f.relPath,
			FileName:        filepath.Base(f.relPath),
			DurationSeconds: f.probe.DurationSeconds,
			SizeBytes:       f.size,
			MimeType:        audioExt[ext],
			BrowserPlayable: browserCodecs[f.probe.Codec] && ext != ".wma" && ext != ".mka",
		}
		if dir := filepath.Dir(f.relPath); dir != c.relPath && IsDiscFolder(filepath.Base(dir)) {
			t.DiscFolder = filepath.Base(dir)
		}
		b.Tracks = append(b.Tracks, t)
		b.DurationSeconds += t.DurationSeconds
		b.SizeBytes += t.SizeBytes

		if len(f.probe.Chapters) > 0 {
			for _, ch := range f.probe.Chapters {
				title := ch.Title
				if title == "" {
					title = "Chapter " + strconv.Itoa(len(b.Chapters)+1)
				}
				b.Chapters = append(b.Chapters, Chapter{
					Index: len(b.Chapters), Title: title, TrackIndex: i,
					StartSeconds: ch.StartSeconds, DurationSeconds: ch.EndSeconds - ch.StartSeconds,
				})
			}
			continue
		}
		title := f.probe.Tags["title"]
		if title == "" || (len(files) > 1 && title == b.Title) {
			title = cleanName(strings.TrimSuffix(t.FileName, filepath.Ext(t.FileName)))
		}
		b.Chapters = append(b.Chapters, Chapter{
			Index: len(b.Chapters), Title: title, TrackIndex: i, DurationSeconds: f.probe.DurationSeconds,
		})
	}

	// Cover: an image file next to the Tracks, else a picture embedded in a Track.
	if img := pickCover(c.images); img != "" {
		b.Cover = &Cover{RelPath: img}
	} else {
		for _, f := range files {
			if f.probe.HasPicture {
				b.Cover = &Cover{RelPath: f.relPath, Embedded: true}
				break
			}
		}
	}
	return b
}

var yearRe = regexp.MustCompile(`\b(1[5-9]|20)\d\d\b`)

func pickCover(images []string) string {
	for _, pref := range []string{"cover", "folder", "front"} {
		for _, img := range images {
			if strings.EqualFold(strings.TrimSuffix(filepath.Base(img), filepath.Ext(img)), pref) {
				return img
			}
		}
	}
	if len(images) > 0 {
		return images[0]
	}
	return ""
}

var peopleSep = regexp.MustCompile(`\s*(?:;|/|&|\band\b|\ben\b)\s*`)

// splitPeople splits "A & B; C" into names. Commas are kept because
// "Tolkien, J.R.R." is one person.
func splitPeople(s string) []string {
	var out []string
	for _, p := range peopleSep.Split(s, -1) {
		if p = strings.TrimSpace(p); p != "" && !containsFold(out, p) {
			out = append(out, p)
		}
	}
	return out
}

var leadingTrackRe = regexp.MustCompile(`^\d+\s*[-._)]\s*`)

// cleanName turns "03 - Guards! Guards!" or "Guards_Guards" into a readable title.
func cleanName(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	if t := leadingTrackRe.ReplaceAllString(s, ""); t != "" {
		s = t
	}
	return strings.TrimSpace(s)
}

func containsFold(list []string, s string) bool {
	for _, v := range list {
		if strings.EqualFold(strings.TrimSpace(v), strings.TrimSpace(s)) {
			return true
		}
	}
	return false
}

func parseFloat(s string) *float64 {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '/'); i >= 0 { // "3/7"
		s = s[:i]
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &f
}

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/cover"
	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/probe"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

func ffmpeg(t *testing.T, args ...string) {
	t.Helper()
	out, err := exec.Command("ffmpeg", append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("ffmpeg %v: %v\n%s", args, err, out)
	}
}

func mkdir(t *testing.T, p string) string {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// tone writes a short MP3 with the given tags.
func tone(t *testing.T, path string, tags ...string) {
	args := []string{"-f", "lavfi", "-i", "sine=frequency=440:duration=1"}
	for i := 0; i+1 < len(tags); i += 2 {
		args = append(args, "-metadata", tags[i]+"="+tags[i+1])
	}
	ffmpeg(t, append(args, "-c:a", "libmp3lame", "-b:a", "32k", filepath.Join(mkdir(t, filepath.Dir(path)), filepath.Base(path)))...)
}

// newTestServer builds a real Library on disk, scans it with ffprobe and
// returns an API server over it where every request is made by an Admin.
func newTestServer(t *testing.T) (*httptest.Server, string) {
	s, root := newTestAPI(t)
	srv := httptest.NewServer(asAdmin(t, s.Store, s.Handler()))
	t.Cleanup(srv.Close)
	return srv, root
}

// newTestAPI builds a real Library on disk (Libraries Fiction and Kids), scans
// it with ffprobe and returns an API server over it, without any Listener.
func newTestAPI(t *testing.T) (*Server, string) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	root := t.TempDir()
	fiction := mkdir(t, filepath.Join(root, "Fiction"))
	mkdir(t, filepath.Join(root, "Kids"))

	tone(t, filepath.Join(fiction, "Dune", "Disc 1", "01.mp3"), "album", "Dune", "artist", "Frank Herbert", "title", "Book One")
	tone(t, filepath.Join(fiction, "Dune", "Disc 2", "01.mp3"), "album", "Dune", "artist", "Frank Herbert", "title", "Book Two")
	ffmpeg(t, "-f", "lavfi", "-i", "color=c=red:s=600x400", "-frames:v", "1", filepath.Join(fiction, "Dune", "cover.jpg"))

	tone(t, filepath.Join(fiction, "Discworld", "01 - The Colour of Magic", "a.mp3"), "album", "The Colour of Magic", "artist", "Terry Pratchett")
	tone(t, filepath.Join(fiction, "Discworld", "02 - The Light Fantastic", "a.mp3"), "album", "The Light Fantastic", "artist", "Terry Pratchett")

	// A single M4B with chapter marks and an embedded Cover.
	tmp := t.TempDir()
	meta := filepath.Join(tmp, "meta.txt")
	os.WriteFile(meta, []byte(";FFMETADATA1\ntitle=Short Stories\nartist=Ann Author\n"+
		"[CHAPTER]\nTIMEBASE=1/1000\nSTART=0\nEND=1000\ntitle=First\n"+
		"[CHAPTER]\nTIMEBASE=1/1000\nSTART=1000\nEND=2000\ntitle=Second\n"), 0o644)
	pic := filepath.Join(tmp, "pic.jpg")
	ffmpeg(t, "-f", "lavfi", "-i", "color=c=blue:s=300x300", "-frames:v", "1", pic)
	ffmpeg(t, "-f", "lavfi", "-i", "sine=duration=2", "-i", pic, "-i", meta,
		"-map", "0:a", "-map", "1:v", "-map_metadata", "2", "-map_chapters", "2",
		"-c:a", "aac", "-b:a", "32k", "-c:v", "copy", "-disposition:v", "attached_pic",
		"-f", "mp4", filepath.Join(fiction, "Short Stories.m4b"))

	data := t.TempDir()
	db, err := store.Open(filepath.Join(data, "auboo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sc := &library.Scanner{Root: root, Prober: probe.FFprobe{}, Cache: db, Sink: db, Unlisted: db}
	if err := sc.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	return &Server{Version: "test", Store: db, Scanner: sc,
		Covers: &cover.Cache{Dir: filepath.Join(data, "covers")}}, root
}

func getJSON(t *testing.T, url string, v any) int {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if v != nil && res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(v); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode
}

type libs struct {
	Libraries []struct {
		ID, Name       string
		AudiobookCount int
	}
}

type books struct {
	Audiobooks []struct {
		ID, Title string
		Authors   []string
		Series    *struct {
			ID, Name string
			Position *float64
		}
		DurationSeconds float64
		HasCover        bool
	}
	NextCursor *string
}

func TestLibraryAPI(t *testing.T) {
	srv, _ := newTestServer(t)
	base := srv.URL + Prefix

	var l libs
	getJSON(t, base+"/libraries", &l)
	if len(l.Libraries) != 2 || l.Libraries[0].Name != "Fiction" || l.Libraries[0].AudiobookCount != 4 || l.Libraries[1].AudiobookCount != 0 {
		t.Fatalf("libraries: %+v", l)
	}
	fiction := l.Libraries[0].ID

	var all books
	getJSON(t, base+"/libraries/"+fiction+"/audiobooks", &all)
	titles := []string{}
	for _, b := range all.Audiobooks {
		titles = append(titles, b.Title)
	}
	want := []string{"The Colour of Magic", "The Light Fantastic", "Dune", "Short Stories"}
	if fmt.Sprint(titles) != fmt.Sprint(want) {
		t.Fatalf("order: got %v, want %v (Series grouped by position, then titles)", titles, want)
	}

	// Paging.
	var page books
	getJSON(t, base+"/libraries/"+fiction+"/audiobooks?limit=3", &page)
	if len(page.Audiobooks) != 3 || page.NextCursor == nil {
		t.Fatalf("page 1: %+v", page)
	}
	getJSON(t, base+"/libraries/"+fiction+"/audiobooks?limit=3&cursor="+*page.NextCursor, &page)
	if len(page.Audiobooks) != 1 || page.NextCursor != nil {
		t.Fatalf("page 2: %+v", page)
	}

	// Search and filters.
	var found books
	getJSON(t, base+"/libraries/"+fiction+"/audiobooks?q="+url.QueryEscape("pratchett light"), &found)
	if len(found.Audiobooks) != 1 || found.Audiobooks[0].Title != "The Light Fantastic" {
		t.Fatalf("search: %+v", found)
	}
	getJSON(t, base+"/libraries/"+fiction+"/audiobooks?author="+url.QueryEscape("frank herbert"), &found)
	if len(found.Audiobooks) != 1 || found.Audiobooks[0].Title != "Dune" {
		t.Fatalf("author filter: %+v", found)
	}

	var series struct {
		Series []struct {
			ID, Name       string
			AudiobookCount int
		}
	}
	getJSON(t, base+"/libraries/"+fiction+"/series", &series)
	if len(series.Series) != 1 || series.Series[0].Name != "Discworld" || series.Series[0].AudiobookCount != 2 {
		t.Fatalf("series: %+v", series)
	}
	getJSON(t, base+"/libraries/"+fiction+"/audiobooks?seriesId="+series.Series[0].ID, &found)
	if len(found.Audiobooks) != 2 || *found.Audiobooks[1].Series.Position != 2 {
		t.Fatalf("series filter: %+v", found)
	}

	// Detail: Dune has two Disc Folders, one Chapter per Track.
	var dune struct {
		Title  string
		Tracks []struct {
			FileName        string
			DiscFolder      *string
			BrowserPlayable bool
		}
		Chapters []struct {
			Title      string
			TrackIndex int
		}
	}
	getJSON(t, base+"/audiobooks/"+all.Audiobooks[2].ID, &dune)
	if len(dune.Tracks) != 2 || *dune.Tracks[1].DiscFolder != "Disc 2" || !dune.Tracks[0].BrowserPlayable {
		t.Fatalf("dune tracks: %+v", dune.Tracks)
	}
	if len(dune.Chapters) != 2 || dune.Chapters[1].Title != "Book Two" || dune.Chapters[1].TrackIndex != 1 {
		t.Fatalf("dune chapters: %+v", dune.Chapters)
	}

	// Detail: the M4B's own chapter marks.
	var stories struct {
		Authors  []string
		Chapters []struct {
			Title        string
			StartSeconds float64
		}
	}
	getJSON(t, base+"/audiobooks/"+all.Audiobooks[3].ID, &stories)
	if len(stories.Chapters) != 2 || stories.Chapters[1].Title != "Second" || stories.Chapters[1].StartSeconds != 1 || stories.Authors[0] != "Ann Author" {
		t.Fatalf("m4b: %+v", stories)
	}

	// Covers: an image file next to the Tracks, and one embedded in the M4B, scaled.
	for _, tc := range []struct {
		id         string
		size, w, h int
	}{{all.Audiobooks[2].ID, 0, 600, 400}, {all.Audiobooks[2].ID, 150, 150, 100}, {all.Audiobooks[3].ID, 64, 64, 64}} {
		u := base + "/audiobooks/" + tc.id + "/cover"
		if tc.size > 0 {
			u += fmt.Sprintf("?size=%d", tc.size)
		}
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		cfg, _, err := image.DecodeConfig(res.Body)
		res.Body.Close()
		if err != nil || cfg.Width != tc.w || cfg.Height != tc.h {
			t.Fatalf("cover %s size %d: %dx%d, %v", tc.id, tc.size, cfg.Width, cfg.Height, err)
		}
	}
	if code := getJSON(t, base+"/audiobooks/"+all.Audiobooks[0].ID+"/cover", nil); code != http.StatusNotFound {
		t.Fatalf("no Cover should be 404, got %d", code)
	}

	// Unknown ids.
	if code := getJSON(t, base+"/audiobooks/nope", nil); code != http.StatusNotFound {
		t.Fatalf("got %d", code)
	}
	if code := getJSON(t, base+"/libraries/nope/audiobooks", nil); code != http.StatusNotFound {
		t.Fatalf("got %d", code)
	}
}

func TestRescanPicksUpChanges(t *testing.T) {
	srv, root := newTestServer(t)
	base := srv.URL + Prefix
	var l libs
	getJSON(t, base+"/libraries", &l)
	kids := l.Libraries[1]

	tone(t, filepath.Join(root, "Kids", "Gruffalo", "1.mp3"), "album", "The Gruffalo")
	res, err := http.Post(base+"/libraries/"+kids.ID+"/scan", "", nil)
	if err != nil || res.StatusCode != http.StatusAccepted {
		t.Fatalf("scan: %v %v", res.StatusCode, err)
	}
	// The Scan runs in the background; wait for it.
	for i := 0; i < 100; i++ {
		var b books
		getJSON(t, base+"/libraries/"+kids.ID+"/audiobooks", &b)
		if len(b.Audiobooks) == 1 {
			if b.Audiobooks[0].Title != "The Gruffalo" {
				t.Fatalf("got %+v", b)
			}
			return
		}
		waitABit()
	}
	t.Fatal("rescan did not add the new Audiobook")
}

func waitABit() { <-time.After(50 * time.Millisecond) }

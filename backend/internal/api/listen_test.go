package api

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type detailIDs struct {
	ID     string
	Tracks []struct {
		FileName  string
		SizeBytes int64
	}
}

// bookByTitle finds an Audiobook id in the Fiction Library of the test server.
func bookByTitle(t *testing.T, base, title string) detailIDs {
	t.Helper()
	var l libs
	getJSON(t, base+"/libraries", &l)
	var all books
	getJSON(t, base+"/libraries/"+l.Libraries[0].ID+"/audiobooks", &all)
	for _, b := range all.Audiobooks {
		if b.Title == title {
			var d detailIDs
			getJSON(t, base+"/audiobooks/"+b.ID, &d)
			return d
		}
	}
	t.Fatalf("no Audiobook %q", title)
	return detailIDs{}
}

func get(t *testing.T, url string, header ...string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, body
}

// probeBytes checks that ffprobe reads data as audio of the given codec and
// returns its duration.
func probeBytes(t *testing.T, data []byte, codec string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "out")
	os.WriteFile(f, data, 0o644)
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "a:0",
		"-show_entries", "stream=codec_name:format=duration", "-of", "default=nw=1:nk=1", f).CombinedOutput()
	if err != nil || !strings.Contains(string(out), codec) {
		t.Fatalf("not %s audio: %v %s", codec, err, out)
	}
	return string(out)
}

func TestStreamOriginalWithRange(t *testing.T) {
	srv, root := newTestServer(t)
	base := srv.URL + Prefix
	dune := bookByTitle(t, base, "Dune")
	original, _ := os.ReadFile(filepath.Join(root, "Fiction", "Dune", "Disc 2", "01.mp3"))

	res, body := get(t, base+"/audiobooks/"+dune.ID+"/tracks/1/stream")
	if res.StatusCode != 200 || !bytes.Equal(body, original) || res.Header.Get("Content-Type") != "audio/mpeg" || res.Header.Get("Accept-Ranges") != "bytes" {
		t.Fatalf("full stream: %d %q, %d bytes", res.StatusCode, res.Header, len(body))
	}
	res, body = get(t, base+"/audiobooks/"+dune.ID+"/tracks/1/stream?format=original", "Range", "bytes=100-199")
	if res.StatusCode != http.StatusPartialContent || !bytes.Equal(body, original[100:200]) {
		t.Fatalf("range: %d, %d bytes", res.StatusCode, len(body))
	}
	if res.Header.Get("Content-Disposition") != "" {
		t.Fatal("a Stream must not be sent as a download")
	}

	for _, u := range []string{"/tracks/2/stream", "/tracks/x/stream", "/tracks/-1/stream"} {
		if res, _ := get(t, base+"/audiobooks/"+dune.ID+u); res.StatusCode != 404 {
			t.Fatalf("%s: %d", u, res.StatusCode)
		}
	}
}

func TestStreamTranscoded(t *testing.T) {
	srv, _ := newTestServer(t)
	base := srv.URL + Prefix
	stories := bookByTitle(t, base, "Short Stories")

	res, body := get(t, base+"/audiobooks/"+stories.ID+"/tracks/0/stream?format=mp3&bitrate=32")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "audio/mpeg" || res.Header.Get("Accept-Ranges") != "none" {
		t.Fatalf("mp3: %d %v", res.StatusCode, res.Header)
	}
	probeBytes(t, body, "mp3")

	res, full := get(t, base+"/audiobooks/"+stories.ID+"/tracks/0/stream?format=aac")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "audio/aac" {
		t.Fatalf("aac: %d %v", res.StatusCode, res.Header)
	}
	probeBytes(t, full, "aac")

	// Starting halfway gives roughly half the audio.
	_, half := get(t, base+"/audiobooks/"+stories.ID+"/tracks/0/stream?format=aac&start=1")
	probeBytes(t, half, "aac")
	if len(half) == 0 || len(half) > len(full)*3/4 {
		t.Fatalf("start=1 should shorten the Stream: %d vs %d bytes", len(half), len(full))
	}

	for _, q := range []string{"format=ogg", "format=aac&bitrate=1000", "format=aac&start=-1", "format=aac&start=99"} {
		if res, _ := get(t, base+"/audiobooks/"+stories.ID+"/tracks/0/stream?"+q); res.StatusCode != 400 {
			t.Fatalf("%s: %d", q, res.StatusCode)
		}
	}
}

func TestDownloads(t *testing.T) {
	srv, root := newTestServer(t)
	base := srv.URL + Prefix

	// One Track.
	dune := bookByTitle(t, base, "Dune")
	res, body := get(t, base+"/audiobooks/"+dune.ID+"/tracks/0/download")
	original, _ := os.ReadFile(filepath.Join(root, "Fiction", "Dune", "Disc 1", "01.mp3"))
	if res.StatusCode != 200 || !bytes.Equal(body, original) || res.Header.Get("Content-Disposition") != `attachment; filename=01.mp3` {
		t.Fatalf("track download: %d %q", res.StatusCode, res.Header.Get("Content-Disposition"))
	}

	// A single-file Audiobook comes as that file, named after the title.
	stories := bookByTitle(t, base, "Short Stories")
	res, body = get(t, base+"/audiobooks/"+stories.ID+"/download")
	m4b, _ := os.ReadFile(filepath.Join(root, "Fiction", "Short Stories.m4b"))
	if res.StatusCode != 200 || !bytes.Equal(body, m4b) || res.Header.Get("Content-Disposition") != `attachment; filename="Short Stories.m4b"` {
		t.Fatalf("single-file download: %d %q", res.StatusCode, res.Header.Get("Content-Disposition"))
	}

	// A multi-Track Audiobook comes as a zip that keeps Disc Folders and the Cover.
	res, body = get(t, base+"/audiobooks/"+dune.ID+"/download")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/zip" || res.Header.Get("Content-Disposition") != `attachment; filename=Dune.zip` {
		t.Fatalf("zip download: %d %v", res.StatusCode, res.Header)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		if f.Name == "Dune/Disc 1/01.mp3" {
			rc, _ := f.Open()
			got, _ := io.ReadAll(rc)
			rc.Close()
			if !bytes.Equal(got, original) {
				t.Fatal("zip entry differs from the original file")
			}
		}
	}
	sort.Strings(names)
	if want := "[Dune/Disc 1/01.mp3 Dune/Disc 2/01.mp3 Dune/cover.jpg]"; strings.Join(names, " ") != strings.Trim(want, "[]") {
		t.Fatalf("zip entries: %v", names)
	}
}

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{"Guards! Guards!": "Guards! Guards!", `a/b:c*?`: "a_b_c__", " .. ": "audiobook", "": "audiobook"} {
		if got := safeName(in); got != want {
			t.Errorf("safeName(%q) = %q, want %q", in, got, want)
		}
	}
}

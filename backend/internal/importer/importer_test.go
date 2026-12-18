package importer

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestParseLink(t *testing.T) {
	ok := map[string]Link{
		"https://www.youtube.com/playlist?list=PLabc_-1":                 {ListID: "PLabc_-1"},
		" https://youtube.com/watch?v=dQw4w9WgXcQ&list=PLx&index=2 ":     {VideoID: "dQw4w9WgXcQ", ListID: "PLx"},
		"https://m.youtube.com/playlist?list=OLAK5uy_abc":                {ListID: "OLAK5uy_abc"},
		"https://music.youtube.com/playlist?list=RDCLAK5uy_k&feature=sh": {ListID: "RDCLAK5uy_k"},
		"https://youtu.be/dQw4w9WgXcQ?list=PLshare":                      {VideoID: "dQw4w9WgXcQ", ListID: "PLshare"},
		"https://youtu.be/dQw4w9WgXcQ":                                   {VideoID: "dQw4w9WgXcQ"},
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":                     {VideoID: "dQw4w9WgXcQ"},
		"https://www.youtube.com/live/dQw4w9WgXcQ?si=x":                  {VideoID: "dQw4w9WgXcQ"},
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ":                  {VideoID: "dQw4w9WgXcQ"},
	}
	for in, want := range ok {
		if got, err := ParseLink(in); err != nil || got != want {
			t.Errorf("ParseLink(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{
		"", "dQw4w9WgXcQ", "PLabc", "https://www.youtube.com/watch?v=short",
		"https://evil.example/watch?v=dQw4w9WgXcQ", "https://youtube.com.evil.example/playlist?list=PLabc",
		"ftp://youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/",
		"https://www.youtube.com/playlist?list=PL%2F..%2Fx",
	} {
		if got, err := ParseLink(in); !errors.Is(err, ErrNotYouTube) {
			t.Errorf("ParseLink(%q) = %+v, %v; want ErrNotYouTube", in, got, err)
		}
	}
}

func TestResolve(t *testing.T) {
	const video, both, list = "https://youtu.be/dQw4w9WgXcQ", "https://youtube.com/watch?v=dQw4w9WgXcQ&list=PLx", "https://youtube.com/playlist?list=PLx"
	const watchURL, listURL = "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/playlist?list=PLx"
	for _, c := range []struct{ raw, kind, wantKind, wantURL string }{
		{video, "", KindVideo, watchURL},
		{list, "", KindPlaylist, listURL},
		{both, KindVideo, KindVideo, watchURL},
		{both, KindPlaylist, KindPlaylist, listURL},
		{video, KindVideo, KindVideo, watchURL},
	} {
		k, u, err := Resolve(c.raw, c.kind)
		if err != nil || k != c.wantKind || u != c.wantURL {
			t.Errorf("Resolve(%q, %q) = %q, %q, %v", c.raw, c.kind, k, u, err)
		}
	}
	for _, c := range []struct {
		raw, kind string
		want      error
	}{
		{both, "", ErrChooseKind},
		{video, KindPlaylist, ErrWrongKind},
		{list, KindVideo, ErrWrongKind},
		{video, "album", ErrWrongKind},
		{"https://vimeo.com/1", "", ErrNotYouTube},
	} {
		if _, _, err := Resolve(c.raw, c.kind); !errors.Is(err, c.want) {
			t.Errorf("Resolve(%q, %q) err = %v, want %v", c.raw, c.kind, err, c.want)
		}
	}
}

func TestFolderName(t *testing.T) {
	for in, want := range map[string]string{
		"Sherlock Holmes: The Complete Stories": "Sherlock Holmes The Complete Stories",
		"a/b\\c":                                "a b c",
		"  ..Hidden..  ":                        "Hidden",
		"":                                      "YouTube playlist",

		"@eaDir":    "YouTube playlist eaDir",
		"Tab\there": "Tab here",
	} {
		if got := FolderName(in, "YouTube playlist "); got != want {
			t.Errorf("FolderName(%q) = %q, want %q", in, got, want)
		}
	}
	if got := FolderName("", "YouTube video dQw4w9WgXcQ"); got != "YouTube video dQw4w9WgXcQ" {
		t.Errorf("FolderName with video fallback = %q", got)
	}
}

func TestFailureMessage(t *testing.T) {
	down := (&Client{Base: "http://127.0.0.1:1"}).do(context.Background(), "GET", "/history", nil, &struct{}{})
	cases := []struct {
		err  error
		want string
	}{
		{&RefusedError{Msg: "This playlist is private"}, "This playlist is private"},
		{down, "metube could not be reached. Is it running? ("},
		{&MetubeError{Err: errors.New("POST /add: 500 Internal Server Error boom")}, "metube answered with an error: POST /add: 500"},
		{errors.New("disk full"), "The import could not start: disk full"},
	}
	for _, c := range cases {
		if got := FailureMessage(c.err); !strings.HasPrefix(got, c.want) {
			t.Errorf("FailureMessage(%v) = %q, want prefix %q", c.err, got, c.want)
		}
	}
}

package probe

import "testing"

func TestParse(t *testing.T) {
	data := []byte(`{
	  "format": {"duration": "125.5", "tags": {"ALBUM": "Guards! Guards!", "artist": "Terry Pratchett"}},
	  "streams": [
	    {"codec_type": "audio", "codec_name": "aac", "tags": {"album": "ignored, format wins"}},
	    {"codec_type": "video", "codec_name": "mjpeg", "disposition": {"attached_pic": 1}}
	  ],
	  "chapters": [
	    {"start_time": "0.000000", "end_time": "60.0", "tags": {"title": "Prologue"}},
	    {"start_time": "60.0", "end_time": "125.5", "tags": {"TITLE": "One"}}
	  ]
	}`)
	r, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if r.DurationSeconds != 125.5 || r.Codec != "aac" || !r.HasPicture {
		t.Fatalf("unexpected result %+v", r)
	}
	if r.Tags["album"] != "Guards! Guards!" || r.Tags["artist"] != "Terry Pratchett" {
		t.Fatalf("tags %v", r.Tags)
	}
	if len(r.Chapters) != 2 || r.Chapters[1].Title != "One" || r.Chapters[1].StartSeconds != 60 {
		t.Fatalf("chapters %+v", r.Chapters)
	}
}

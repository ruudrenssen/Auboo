package importer

import "testing"

func TestPlaylistURL(t *testing.T) {
	ok := map[string]string{
		"https://www.youtube.com/playlist?list=PLabc_-1":                 "https://www.youtube.com/playlist?list=PLabc_-1",
		" https://youtube.com/watch?v=dQw4w9WgXcQ&list=PLx&index=3 ":     "https://www.youtube.com/playlist?list=PLx",
		"https://m.youtube.com/playlist?list=OLAK5uy_abc":                "https://www.youtube.com/playlist?list=OLAK5uy_abc",
		"https://music.youtube.com/playlist?list=RDCLAK5uy_k&feature=sh": "https://www.youtube.com/playlist?list=RDCLAK5uy_k",
		"https://youtu.be/dQw4w9WgXcQ?list=PLshare":                      "https://www.youtube.com/playlist?list=PLshare",
	}
	for in, want := range ok {
		if got, err := PlaylistURL(in); err != nil || got != want {
			t.Errorf("PlaylistURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"", "PLabc", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "https://evil.example/playlist?list=PLabc",
		"ftp://youtube.com/playlist?list=PLabc", "https://www.youtube.com/playlist?list=PL%2F..%2Fx",
		"https://youtube.com.evil.example/playlist?list=PLabc",
	} {
		if got, err := PlaylistURL(in); err == nil {
			t.Errorf("PlaylistURL(%q) = %q, want an error", in, got)
		}
	}
}

func TestFolderName(t *testing.T) {
	for in, want := range map[string]string{
		"Sherlock Holmes: The Complete Stories": "Sherlock Holmes The Complete Stories",
		"a/b\\c":                                "a b c",
		"  ..Hidden..  ":                        "Hidden",
		"":                                      "YouTube playlist",
		"@eaDir":                                "YouTube playlist eaDir",
		"Tab\there":                             "Tab here",
	} {
		if got := FolderName(in); got != want {
			t.Errorf("FolderName(%q) = %q, want %q", in, got, want)
		}
	}
}

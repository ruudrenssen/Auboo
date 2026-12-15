package library

import (
	"testing"

	"github.com/ruudrenssen/auboo/backend/internal/probe"
)

var lib = Library{ID: "lib", Name: "Fiction"}

func f(rel string, dur float64, tags map[string]string, chapters ...probe.Chapter) fileInfo {
	return fileInfo{relPath: rel, size: 100, probe: probe.Result{DurationSeconds: dur, Codec: "mp3", Tags: tags, Chapters: chapters}}
}

func TestBuildMultiTrack(t *testing.T) {
	pos := 3.0
	c := candidate{relPath: "Discworld/03 Guards", seriesName: "Discworld", seriesPos: &pos,
		files:  []string{"Discworld/03 Guards/CD1/01.mp3", "Discworld/03 Guards/CD1/02.mp3"},
		images: []string{"Discworld/03 Guards/back.jpg", "Discworld/03 Guards/Cover.JPG"}}
	tags := map[string]string{"album": "Guards! Guards!", "artist": "Terry Pratchett", "composer": "Nigel Planer & Tony Robinson", "date": "1989-11-01", "title": "Guards! Guards!"}
	b := build(lib, c, []fileInfo{
		f(c.files[0], 60, tags),
		f(c.files[1], 30, map[string]string{"title": "The Watch"}),
	})
	if b.Title != "Guards! Guards!" || len(b.Authors) != 1 || len(b.Narrators) != 2 || *b.Year != 1989 {
		t.Fatalf("metadata: %+v", b)
	}
	if b.SeriesName != "Discworld" || *b.SeriesPosition != 3 || b.SeriesID == "" {
		t.Fatalf("series: %+v", b)
	}
	if b.DurationSeconds != 90 || b.SizeBytes != 200 {
		t.Fatalf("totals: %v %v", b.DurationSeconds, b.SizeBytes)
	}
	if len(b.Chapters) != 2 || b.Chapters[0].Title != "01" || b.Chapters[1].Title != "The Watch" {
		t.Fatalf("one Chapter per Track, titled from the Track: %+v", b.Chapters)
	}
	if b.Tracks[0].DiscFolder != "CD1" || !b.Tracks[0].BrowserPlayable {
		t.Fatalf("track: %+v", b.Tracks[0])
	}
	if b.Cover == nil || b.Cover.RelPath != "Discworld/03 Guards/Cover.JPG" || b.Cover.Embedded {
		t.Fatalf("cover: %+v", b.Cover)
	}
}

func TestBuildSingleFileWithChapterMarks(t *testing.T) {
	c := candidate{relPath: "Book.m4b", files: []string{"Book.m4b"}}
	fi := f("Book.m4b", 100, map[string]string{"title": "The Book", "album_artist": "A. Writer; B. Writer", "series": "Saga", "series-part": "2"},
		probe.Chapter{Title: "Intro", StartSeconds: 0, EndSeconds: 40}, probe.Chapter{StartSeconds: 40, EndSeconds: 100})
	fi.probe.HasPicture = true
	b := build(lib, c, []fileInfo{fi})
	if b.Title != "The Book" || len(b.Authors) != 2 {
		t.Fatalf("metadata: %+v", b)
	}
	if b.SeriesName != "Saga" || b.SeriesPosition == nil || *b.SeriesPosition != 2 {
		t.Fatalf("Series from tags as fallback: %+v", b)
	}
	if len(b.Chapters) != 2 || b.Chapters[1].Title != "Chapter 2" || b.Chapters[1].StartSeconds != 40 || b.Chapters[1].DurationSeconds != 60 {
		t.Fatalf("chapter marks: %+v", b.Chapters)
	}
	if b.Cover == nil || !b.Cover.Embedded {
		t.Fatalf("embedded cover: %+v", b.Cover)
	}
}

func TestBuildAuthorFolderIsNotASeries(t *testing.T) {
	c := candidate{relPath: "Terry Pratchett/Mort", seriesName: "Terry Pratchett", files: []string{"Terry Pratchett/Mort/1.mp3"}}
	b := build(lib, c, []fileInfo{f(c.files[0], 1, map[string]string{"artist": "Terry Pratchett"})})
	if b.SeriesName != "" {
		t.Fatalf("an Author folder must not become a Series: %+v", b)
	}
	if b.Title != "Mort" {
		t.Fatalf("title from folder name: %q", b.Title)
	}
}

func TestSplitPeople(t *testing.T) {
	got := splitPeople("Tolkien, J.R.R. & Christopher Tolkien; Tolkien, J.R.R.")
	if len(got) != 2 || got[0] != "Tolkien, J.R.R." {
		t.Fatalf("%q", got)
	}
}

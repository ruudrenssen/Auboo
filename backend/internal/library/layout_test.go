package library

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// touch creates empty files (and their folders) under root.
func touch(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, p := range paths {
		abs := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func byPath(cands []candidate) map[string]candidate {
	m := map[string]candidate{}
	for _, c := range cands {
		m[c.relPath] = c
	}
	return m
}

func TestFindCandidates(t *testing.T) {
	root := t.TempDir()
	touch(t, root,
		"Single.m4b",
		"Dune/Disc 1/01.mp3", "Dune/Disc 1/02.mp3", "Dune/Disc 2/01.mp3", "Dune/cover.jpg",
		"Discworld/01 - The Colour of Magic/a.mp3",
		"Discworld/03 Equal Rites/a.mp3", "Discworld/03 Equal Rites/CD2/b.mp3",
		"Tolkien/The Hobbit/10.mp3", "Tolkien/The Hobbit/2.mp3", "Tolkien/The Hobbit/1.mp3",
		"Plain Book/track.ogg", "Plain Book/notes.txt",
		"Dune/@eaDir/junk.mp3", ".hidden/x.mp3", "#recycle/old/x.mp3",
		"Empty/folder/readme.txt",
	)
	cands, err := findCandidates(root)
	if err != nil {
		t.Fatal(err)
	}
	got := byPath(cands)
	if len(got) != 6 {
		t.Fatalf("want 6 Audiobooks, got %d: %v", len(got), cands)
	}

	if c := got["Single.m4b"]; !reflect.DeepEqual(c.files, []string{"Single.m4b"}) {
		t.Errorf("root file: %+v", c)
	}

	dune := got["Dune"]
	if want := []string{"Dune/Disc 1/01.mp3", "Dune/Disc 1/02.mp3", "Dune/Disc 2/01.mp3"}; !reflect.DeepEqual(dune.files, want) {
		t.Errorf("Disc Folders should merge into one Audiobook: %v", dune.files)
	}
	if dune.seriesName != "" || !reflect.DeepEqual(dune.images, []string{"Dune/cover.jpg"}) {
		t.Errorf("Dune: %+v", dune)
	}

	colour := got["Discworld/01 - The Colour of Magic"]
	if colour.seriesName != "Discworld" || colour.seriesPos == nil || *colour.seriesPos != 1 {
		t.Errorf("Series from folder: %+v", colour)
	}
	rites := got["Discworld/03 Equal Rites"]
	if len(rites.files) != 2 || rites.seriesPos == nil || *rites.seriesPos != 3 {
		t.Errorf("book with CD sub-folder: %+v", rites)
	}

	hobbit := got["Tolkien/The Hobbit"]
	if want := []string{"Tolkien/The Hobbit/1.mp3", "Tolkien/The Hobbit/2.mp3", "Tolkien/The Hobbit/10.mp3"}; !reflect.DeepEqual(hobbit.files, want) {
		t.Errorf("natural order: %v", hobbit.files)
	}

	if c := got["Plain Book"]; len(c.files) != 1 || c.seriesName != "" {
		t.Errorf("plain book: %+v", c)
	}
}

func TestIsDiscFolder(t *testing.T) {
	for name, want := range map[string]bool{
		"Disc 1": true, "CD2": true, "cd_03": true, "Part 1": true, "Deel 2": true, "disk-4": true,
		"Discworld": false, "Partners": false, "The Hobbit": false, "CD": false,
	} {
		if IsDiscFolder(name) != want {
			t.Errorf("IsDiscFolder(%q) = %v", name, !want)
		}
	}
}

func TestLeadingNumber(t *testing.T) {
	for name, want := range map[string]float64{"03 - Title": 3, "Book 2 Title": 2, "#4 X": 4, "2.5 Novella": 2.5} {
		if got := leadingNumber(name); got == nil || *got != want {
			t.Errorf("leadingNumber(%q) = %v, want %v", name, got, want)
		}
	}
	if leadingNumber("Guards! Guards!") != nil {
		t.Error("no number expected")
	}
}

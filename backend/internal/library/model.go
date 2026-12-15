// Package library turns Library Folders into Audiobooks, following the rules in
// CONTEXT.md and ADR 0004.
package library

// Library is one top-level folder of the mounted library directory.
type Library struct {
	ID   string
	Name string
	Path string // absolute path of the Library Folder
}

// Audiobook is one listenable work found in a Library Folder.
type Audiobook struct {
	ID             string
	LibraryID      string
	RelPath        string // folder or file, relative to the Library Folder
	Title          string
	Authors        []string
	Narrators      []string
	SeriesID       string // empty when not in a Series
	SeriesName     string
	SeriesPosition *float64
	Description    string
	Year           *int
	// DurationSeconds and SizeBytes are summed over all Tracks.
	DurationSeconds float64
	SizeBytes       int64
	Tracks          []Track
	Chapters        []Chapter
	Cover           *Cover
}

// Track is one audio file of an Audiobook.
type Track struct {
	Index           int
	RelPath         string // relative to the Library Folder
	FileName        string
	DiscFolder      string
	DurationSeconds float64
	SizeBytes       int64
	MimeType        string
	BrowserPlayable bool
}

// Chapter is a named position in an Audiobook.
type Chapter struct {
	Index           int
	Title           string
	TrackIndex      int
	StartSeconds    float64
	DurationSeconds float64
}

// Cover says where an Audiobook's Cover image comes from.
type Cover struct {
	RelPath  string // image file, or the audio file holding an embedded picture
	Embedded bool
}

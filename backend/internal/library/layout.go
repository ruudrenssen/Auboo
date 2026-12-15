package library

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// candidate is an Audiobook found by folder layout alone, before reading tags.
type candidate struct {
	relPath    string   // folder or single file, relative to the Library Folder
	files      []string // audio files, relative to the Library Folder, in play order
	images     []string // image files in the Audiobook folder
	seriesName string   // from the parent folder, if any (ADR 0004)
	seriesPos  *float64 // from a leading number in the folder name
}

var audioExt = map[string]string{
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".m4b": "audio/mp4", ".mp4": "audio/mp4",
	".aac": "audio/aac", ".ogg": "audio/ogg", ".oga": "audio/ogg", ".opus": "audio/ogg",
	".flac": "audio/flac", ".wav": "audio/wav", ".wma": "audio/x-ms-wma",
	".aif": "audio/aiff", ".aiff": "audio/aiff", ".ape": "audio/ape",
	".mka": "audio/x-matroska", ".webm": "audio/webm",
}

var imageExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

// discFolderRe matches Disc Folder names such as "Disc 1", "CD2", "Part 03", "Deel 1".
var discFolderRe = regexp.MustCompile(`(?i)^(disc|disk|cd|part|deel|schijf)[\s._-]*\d+\b`)

// IsDiscFolder reports whether a folder name marks a Disc Folder.
func IsDiscFolder(name string) bool { return discFolderRe.MatchString(strings.TrimSpace(name)) }

func ignored(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "@") || strings.HasPrefix(name, "#") || strings.HasPrefix(name, "$") {
		return true // hidden files, Synology @eaDir, #recycle, $RECYCLE.BIN
	}
	return name == "lost+found"
}

type dirListing struct {
	audio, images, dirs []string // names
}

func list(abs string) (dirListing, error) {
	entries, err := os.ReadDir(abs)
	if err != nil {
		return dirListing{}, err
	}
	var l dirListing
	for _, e := range entries {
		name := e.Name()
		if ignored(name) {
			continue
		}
		info, err := os.Stat(filepath.Join(abs, name)) // follows symlinks
		if err != nil {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		switch {
		case info.IsDir():
			l.dirs = append(l.dirs, name)
		case audioExt[ext] != "":
			l.audio = append(l.audio, name)
		case imageExt[ext]:
			l.images = append(l.images, name)
		}
	}
	sortNatural(l.audio)
	sortNatural(l.images)
	sortNatural(l.dirs)
	return l, nil
}

// findCandidates walks a Library Folder and applies the layout rules:
//   - a folder with audio files is one Audiobook, together with its Disc Folders;
//   - a folder with only Disc Folders is one Audiobook;
//   - audio files directly in the Library Folder are one Audiobook each;
//   - a folder whose sub-folders are Audiobooks is their Series.
func findCandidates(root string) ([]candidate, error) {
	var out []candidate
	var walk func(rel, seriesName string, isRoot bool) error
	walk = func(rel, seriesName string, isRoot bool) error {
		l, err := list(filepath.Join(root, rel))
		if err != nil {
			return err
		}
		var discs, others []string
		for _, d := range l.dirs {
			if IsDiscFolder(d) && !isRoot {
				discs = append(discs, d)
			} else {
				others = append(others, d)
			}
		}

		if isRoot {
			for _, f := range l.audio {
				out = append(out, candidate{relPath: f, files: []string{f}})
			}
		} else if len(l.audio) > 0 || (len(discs) > 0 && len(others) == 0) {
			c := candidate{relPath: rel, seriesName: seriesName}
			if seriesName != "" {
				c.seriesPos = leadingNumber(filepath.Base(rel))
			}
			for _, f := range l.audio {
				c.files = append(c.files, filepath.Join(rel, f))
			}
			for _, d := range discs {
				files, err := allAudio(root, filepath.Join(rel, d))
				if err != nil {
					return err
				}
				c.files = append(c.files, files...)
			}
			for _, img := range l.images {
				c.images = append(c.images, filepath.Join(rel, img))
			}
			out = append(out, c)
			discs = nil // consumed by this Audiobook
		}

		// Sub-folders that are not part of an Audiobook found here.
		childSeries := ""
		if !isRoot && len(l.audio) == 0 {
			childSeries = filepath.Base(rel)
		}
		for _, d := range append(others, discs...) {
			if err := walk(filepath.Join(rel, d), childSeries, false); err != nil {
				return err
			}
		}
		return nil
	}
	return out, walk("", "", true)
}

// allAudio lists every audio file under a folder, in play order.
func allAudio(root, rel string) ([]string, error) {
	l, err := list(filepath.Join(root, rel))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range l.audio {
		out = append(out, filepath.Join(rel, f))
	}
	for _, d := range l.dirs {
		sub, err := allAudio(root, filepath.Join(rel, d))
		if err != nil {
			return nil, err
		}
		out = append(out, sub...)
	}
	return out, nil
}

var leadingNumRe = regexp.MustCompile(`^(?i)(?:book|boek|vol(?:ume)?\.?|deel|#)?\s*(\d+(?:\.\d+)?)\b`)

// leadingNumber reads a Series position from names like "03 - Title" or "Book 3".
func leadingNumber(name string) *float64 {
	m := leadingNumRe.FindStringSubmatch(strings.TrimSpace(name))
	if m == nil {
		return nil
	}
	return parseFloat(m[1])
}

// sortNatural sorts names so that "2" comes before "10".
func sortNatural(names []string) {
	sort.SliceStable(names, func(i, j int) bool { return naturalLess(names[i], names[j]) })
}

func naturalLess(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		ad, bd := isDigit(a[0]), isDigit(b[0])
		if ad && bd {
			na, ra := takeDigits(a)
			nb, rb := takeDigits(b)
			na, nb = strings.TrimLeft(na, "0"), strings.TrimLeft(nb, "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			a, b = ra, rb
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func takeDigits(s string) (string, string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unicode"
)

// Unlister remembers which Library Folders an Admin removed (ADR 0011).
type Unlister interface {
	UnlistedLibraries(ctx context.Context) (map[string]bool, error)
	UnlistLibrary(ctx context.Context, name string) error
	RelistLibrary(ctx context.Context, name string) error
}

var (
	// ErrBadLibraryName is returned for a name that can't be a Library Folder.
	ErrBadLibraryName = errors.New("bad library name")
	// ErrLibraryExists is returned when adding a Library that is already listed.
	ErrLibraryExists = errors.New("library exists")
	// ErrNotWritable is returned when the service may not create a folder in Root.
	ErrNotWritable = errors.New("library folder not writable")
)

// MaxLibraryNameLength is the longest Library name, in characters.
const MaxLibraryNameLength = 100

// CleanLibraryName trims a name and checks that it can be a Library Folder:
// one folder name, not hidden or otherwise skipped by the Scan.
func CleanLibraryName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "", name == ".", name == "..":
		return "", fmt.Errorf("%w: give the Library a name", ErrBadLibraryName)
	case len([]rune(name)) > MaxLibraryNameLength:
		return "", fmt.Errorf("%w: use at most %d characters", ErrBadLibraryName, MaxLibraryNameLength)
	case strings.ContainsAny(name, `/\`):
		return "", fmt.Errorf("%w: a name can't contain / or \\", ErrBadLibraryName)
	case ignored(name):
		return "", fmt.Errorf("%w: a name can't start with . @ # or $", ErrBadLibraryName)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%w: a name can't contain control characters", ErrBadLibraryName)
		}
	}
	return name, nil
}

// folders lists every Library Folder in Root, listed or not.
func (s *Scanner) folders() ([]Library, error) {
	entries, err := os.ReadDir(s.Root)
	if err != nil {
		return nil, err
	}
	var libs []Library
	for _, e := range entries {
		if ignored(e.Name()) {
			continue
		}
		abs := filepath.Join(s.Root, e.Name())
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			continue
		}
		libs = append(libs, Library{ID: ID(e.Name()), Name: e.Name(), Path: abs})
	}
	sort.Slice(libs, func(i, j int) bool { return naturalLess(libs[i].Name, libs[j].Name) })
	return libs, nil
}

func (s *Scanner) unlisted(ctx context.Context) (map[string]bool, error) {
	if s.Unlisted == nil {
		return map[string]bool{}, nil
	}
	return s.Unlisted.UnlistedLibraries(ctx)
}

// UnlistedLibraries lists the Library Folders an Admin removed that are still on disk.
func (s *Scanner) UnlistedLibraries(ctx context.Context) ([]Library, error) {
	all, err := s.folders()
	if err != nil {
		return nil, err
	}
	hidden, err := s.unlisted(ctx)
	if err != nil {
		return nil, err
	}
	var out []Library
	for _, l := range all {
		if hidden[l.Name] {
			out = append(out, l)
		}
	}
	return out, nil
}

// AddLibrary makes a Library with the given name: it lists an unlisted Library
// Folder of that name again, or else creates the folder. It doesn't scan.
// created reports whether a new, empty folder was made.
func (s *Scanner) AddLibrary(ctx context.Context, name string) (lib Library, created bool, err error) {
	name, err = CleanLibraryName(name)
	if err != nil {
		return Library{}, false, err
	}
	hidden, err := s.unlisted(ctx)
	if err != nil {
		return Library{}, false, err
	}
	lib = Library{ID: ID(name), Name: name, Path: filepath.Join(s.Root, name)}
	// Match an existing folder whatever its case, as some file systems do.
	all, err := s.folders()
	if err != nil {
		return Library{}, false, err
	}
	for _, l := range all {
		if !strings.EqualFold(l.Name, name) {
			continue
		}
		if !hidden[l.Name] {
			return Library{}, false, ErrLibraryExists
		}
		if err := s.Unlisted.RelistLibrary(ctx, l.Name); err != nil {
			return Library{}, false, err
		}
		return l, false, nil
	}
	if err := os.Mkdir(lib.Path, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return Library{}, false, ErrLibraryExists // a file, or a folder made just now
		}
		if errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EROFS) {
			return Library{}, false, fmt.Errorf("%w: %v", ErrNotWritable, err)
		}
		return Library{}, false, err
	}
	// A folder of that name unlisted earlier and since deleted must not hide this one.
	if s.Unlisted != nil && hidden[name] {
		if err := s.Unlisted.RelistLibrary(ctx, name); err != nil {
			return Library{}, false, err
		}
	}
	return lib, true, nil
}

// RemoveLibrary unlists a Library: Auboo forgets it and the Scan skips its
// folder, but the folder and its books stay on disk (ADR 0011).
func (s *Scanner) RemoveLibrary(ctx context.Context, id string) error {
	if s.Unlisted == nil {
		return errors.New("no store for unlisted Libraries")
	}
	libs, err := s.Libraries()
	if err != nil {
		return err
	}
	for _, l := range libs {
		if l.ID == id {
			if err := s.Unlisted.UnlistLibrary(ctx, l.Name); err != nil {
				return err
			}
			return s.Prune(ctx)
		}
	}
	return ErrUnknownLibrary
}

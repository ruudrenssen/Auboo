package importer

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// The kinds of YouTube Import: one video, or a whole playlist.
const (
	KindVideo    = "video"
	KindPlaylist = "playlist"
)

var (
	// ErrNotYouTube is returned for a link that names no YouTube video or playlist.
	ErrNotYouTube = errors.New("not a YouTube video or playlist link")
	// ErrChooseKind is returned for a link that names both a video and its
	// playlist when the caller did not say which one it wants.
	ErrChooseKind = errors.New("the link names a video and a playlist; choose one")
	// ErrWrongKind is returned when the kind asked for is unknown or the link lacks it.
	ErrWrongKind = errors.New("the link has no such video or playlist")
)

var (
	playlistID = regexp.MustCompile(`^[A-Za-z0-9_-]{2,64}$`)
	videoID    = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
)

// Link is what a YouTube link points at: a video, a playlist, or a video
// inside a playlist.
type Link struct {
	VideoID, ListID string
}

// ParseLink reads the video and playlist ids from a YouTube link. It knows
// watch?v=, youtu.be/<id>, /shorts/<id> and /live/<id> for videos and
// list= for playlists.
func ParseLink(raw string) (Link, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return Link{}, ErrNotYouTube
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com", "youtu.be":
	default:
		return Link{}, ErrNotYouTube
	}
	var l Link
	if list := u.Query().Get("list"); playlistID.MatchString(list) {
		l.ListID = list
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	v := u.Query().Get("v")
	switch {
	case host == "youtu.be":
		v = parts[0]
	case len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "live"):
		v = parts[1]
	}
	if videoID.MatchString(v) {
		l.VideoID = v
	}
	if l == (Link{}) {
		return l, ErrNotYouTube
	}
	return l, nil
}

// VideoURL is the plain form of the link's video.
func (l Link) VideoURL() string { return "https://www.youtube.com/watch?v=" + l.VideoID }

// PlaylistURL is the plain form of the link's playlist.
func (l Link) PlaylistURL() string { return "https://www.youtube.com/playlist?list=" + l.ListID }

// Resolve decides what to import from a link and the kind the caller asked
// for, which may be empty when the link names only one thing. It returns the
// kind and the plain URL to hand to metube.
func Resolve(raw, kind string) (string, string, error) {
	l, err := ParseLink(raw)
	if err != nil {
		return "", "", err
	}
	switch kind {
	case "":
		if l.VideoID != "" && l.ListID != "" {
			return "", "", ErrChooseKind
		}
		if l.ListID != "" {
			return KindPlaylist, l.PlaylistURL(), nil
		}
		return KindVideo, l.VideoURL(), nil
	case KindVideo:
		if l.VideoID != "" {
			return KindVideo, l.VideoURL(), nil
		}
	case KindPlaylist:
		if l.ListID != "" {
			return KindPlaylist, l.PlaylistURL(), nil
		}
	}
	return "", "", ErrWrongKind
}

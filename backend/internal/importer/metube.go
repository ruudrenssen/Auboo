package importer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Playlist is what metube reads from a playlist before downloading it.
type Playlist struct {
	Title   string
	Entries int
}

// Item is one download in metube's history: a single video of a playlist.
type Item struct {
	URL    string
	Folder string
	// Status is metube's own: pending, queued, preparing, downloading,
	// finished or error, among others.
	Status string
	Msg    string
	// Percent is how far a running download is, 0 to 100.
	Percent float64
}

// Finished reports whether metube is done with the item, one way or the other.
func (i Item) Finished() bool { return i.Status == "finished" || i.Status == "error" }

// Metube is the part of metube's HTTP API that Playlist Import uses (ADR 0009).
type Metube interface {
	// Browse reads a playlist's title and entries without downloading.
	Browse(ctx context.Context, url string) (Playlist, error)
	// Add queues every entry of the playlist as an audio download into
	// folder, relative to metube's audio download directory.
	Add(ctx context.Context, url, folder string) error
	// History lists metube's queued, pending and finished downloads.
	History(ctx context.Context) ([]Item, error)
}

// Client talks to a metube instance over HTTP.
type Client struct {
	// Base is metube's address, such as http://metube:8081.
	Base string
	HTTP *http.Client
}

func (c *Client) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	// Adding a long playlist makes metube read every entry first.
	return &http.Client{Timeout: 10 * time.Minute}
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.Base, "/")+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.client().Do(req)
	if err != nil {
		return &MetubeError{Err: err, Unreachable: true}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return &MetubeError{Err: err}
	}
	if res.StatusCode != http.StatusOK {
		return &MetubeError{Err: fmt.Errorf("%s %s: %s %s", method, path, res.Status, strings.TrimSpace(string(data)))}
	}
	if err := json.Unmarshal(data, out); err != nil {
		return &MetubeError{Err: fmt.Errorf("%s %s: %w", method, path, err)}
	}
	return nil
}

// MetubeError is a failed call to metube. Unreachable means no answer came
// at all, such as when the metube container is not running.
type MetubeError struct {
	Err         error
	Unreachable bool
}

func (e *MetubeError) Error() string { return "metube: " + e.Err.Error() }
func (e *MetubeError) Unwrap() error { return e.Err }

type statusReply struct {
	Status  string `json:"status"`
	Msg     string `json:"msg"`
	Title   string `json:"title"`
	Entries []struct {
		URL string `json:"url"`
	} `json:"entries"`
}

func (r statusReply) err() error {
	if r.Status == "error" {
		if r.Msg == "" {
			r.Msg = "metube could not read the playlist"
		}
		return &RefusedError{Msg: r.Msg}
	}
	return nil
}

// RefusedError is metube saying no, such as for a private or empty playlist.
type RefusedError struct{ Msg string }

func (e *RefusedError) Error() string { return e.Msg }

// IsRefused reports whether err is metube refusing the playlist, rather than
// metube being unreachable.
func IsRefused(err error) bool {
	var r *RefusedError
	return errors.As(err, &r)
}

// Browse implements Metube.
func (c *Client) Browse(ctx context.Context, url string) (Playlist, error) {
	var r statusReply
	if err := c.do(ctx, http.MethodPost, "/browse", map[string]any{"url": url}, &r); err != nil {
		return Playlist{}, err
	}
	if err := r.err(); err != nil {
		return Playlist{}, err
	}
	return Playlist{Title: r.Title, Entries: len(r.Entries)}, nil
}

// Add implements Metube. Audio is kept as M4A, which is what YouTube serves
// (ADR 0008); the file names come from metube's OUTPUT_TEMPLATE_PLAYLIST, or
// OUTPUT_TEMPLATE for a single video. audio_tags with_cover makes metube
// write the tags, cover and YouTube's chapters into the file (ADR 0012).
func (c *Client) Add(ctx context.Context, url, folder string) error {
	var r statusReply
	err := c.do(ctx, http.MethodPost, "/add", map[string]any{
		"url": url, "download_type": "audio", "format": "m4a", "quality": "best", "audio_tags": "with_cover",
		"folder": folder, "auto_start": true, "playlist_item_limit": 0,
	}, &r)
	if err != nil {
		return err
	}
	// metube keeps one queue entry per URL, so the same video or playlist
	// that is still downloading is not queued again; this Import would then
	// wait for items that never come.
	if r.Status != "error" && strings.HasPrefix(r.Msg, "Already in queue") {
		return &RefusedError{Msg: "This is already being downloaded by another import. Try again when that one is done."}
	}
	return r.err()
}

// History implements Metube.
func (c *Client) History(ctx context.Context) ([]Item, error) {
	type info struct {
		URL     string   `json:"url"`
		Folder  *string  `json:"folder"`
		Status  string   `json:"status"`
		Msg     *string  `json:"msg"`
		Error   *string  `json:"error"`
		Percent *float64 `json:"percent"`
	}
	var r struct {
		Done    []info `json:"done"`
		Queue   []info `json:"queue"`
		Pending []info `json:"pending"`
	}
	if err := c.do(ctx, http.MethodGet, "/history", nil, &r); err != nil {
		return nil, err
	}
	var out []Item
	for _, list := range [][]info{r.Queue, r.Pending, r.Done} {
		for _, i := range list {
			it := Item{URL: i.URL, Status: i.Status}
			if i.Folder != nil {
				it.Folder = *i.Folder
			}
			if i.Msg != nil {
				it.Msg = *i.Msg
			}
			if it.Msg == "" && i.Error != nil {
				it.Msg = *i.Error
			}
			if i.Percent != nil {
				it.Percent = *i.Percent
			}
			out = append(out, it)
		}
	}
	return out, nil
}

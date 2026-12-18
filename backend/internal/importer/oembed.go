package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// VideoTitles looks up a YouTube video's title. metube's browse only reads
// playlists, so a single video's title, which names its Audiobook folder,
// comes from here.
type VideoTitles interface {
	VideoTitle(ctx context.Context, videoURL string) (string, error)
}

// OEmbed reads video titles from YouTube's public oEmbed endpoint, which
// needs no key.
type OEmbed struct {
	// Base is the endpoint; empty means https://www.youtube.com/oembed.
	Base string
	HTTP *http.Client
}

// VideoTitle implements VideoTitles.
func (o *OEmbed) VideoTitle(ctx context.Context, videoURL string) (string, error) {
	base := o.Base
	if base == "" {
		base = "https://www.youtube.com/oembed"
	}
	c := o.HTTP
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		base+"?format=json&url="+url.QueryEscape(videoURL), nil)
	if err != nil {
		return "", err
	}
	res, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("oembed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("oembed: %s", res.Status)
	}
	var r struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&r); err != nil {
		return "", fmt.Errorf("oembed: %w", err)
	}
	return r.Title, nil
}

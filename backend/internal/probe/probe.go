// Package probe reads technical details and tags from audio files with ffprobe.
package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Result is what the scanner needs to know about one audio file.
type Result struct {
	DurationSeconds float64           `json:"duration"`
	Codec           string            `json:"codec"`
	Tags            map[string]string `json:"tags"` // keys lower-cased
	Chapters        []Chapter         `json:"chapters"`
	HasPicture      bool              `json:"hasPicture"`
}

// Chapter is a chapter mark inside one file.
type Chapter struct {
	Title        string  `json:"title"`
	StartSeconds float64 `json:"start"`
	EndSeconds   float64 `json:"end"`
}

// Prober reads one file.
type Prober interface {
	Probe(ctx context.Context, path string) (Result, error)
}

// FFprobe runs the ffprobe binary.
type FFprobe struct {
	// Bin is the ffprobe executable; empty means "ffprobe" on PATH.
	Bin string
}

type ffOutput struct {
	Format struct {
		Duration string            `json:"duration"`
		Tags     map[string]string `json:"tags"`
	} `json:"format"`
	Streams []struct {
		CodecType   string            `json:"codec_type"`
		CodecName   string            `json:"codec_name"`
		Disposition map[string]int    `json:"disposition"`
		Tags        map[string]string `json:"tags"`
	} `json:"streams"`
	Chapters []struct {
		StartTime string            `json:"start_time"`
		EndTime   string            `json:"end_time"`
		Tags      map[string]string `json:"tags"`
	} `json:"chapters"`
}

// Probe implements Prober.
func (f FFprobe) Probe(ctx context.Context, path string) (Result, error) {
	bin := f.Bin
	if bin == "" {
		bin = "ffprobe"
	}
	cmd := exec.CommandContext(ctx, bin, "-v", "error", "-print_format", "json",
		"-show_format", "-show_streams", "-show_chapters", "--", path)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return Result{}, fmt.Errorf("ffprobe %s: %w: %s", path, err, strings.TrimSpace(stderr.String()))
	}
	return parse(stdout.Bytes())
}

func parse(data []byte) (Result, error) {
	var out ffOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return Result{}, fmt.Errorf("parse ffprobe output: %w", err)
	}
	r := Result{Tags: map[string]string{}}
	r.DurationSeconds, _ = strconv.ParseFloat(out.Format.Duration, 64)
	addTags(r.Tags, out.Format.Tags)
	for _, s := range out.Streams {
		switch {
		case s.CodecType == "audio" && r.Codec == "":
			r.Codec = s.CodecName
			addTags(r.Tags, s.Tags) // e.g. Ogg/Opus keep tags on the stream
		case s.CodecType == "video" && s.Disposition["attached_pic"] == 1:
			r.HasPicture = true
		}
	}
	for _, c := range out.Chapters {
		start, _ := strconv.ParseFloat(c.StartTime, 64)
		end, _ := strconv.ParseFloat(c.EndTime, 64)
		title := ""
		for k, v := range c.Tags {
			if strings.EqualFold(k, "title") {
				title = strings.TrimSpace(v)
			}
		}
		r.Chapters = append(r.Chapters, Chapter{Title: title, StartSeconds: start, EndSeconds: end})
	}
	return r, nil
}

// addTags copies tags with lower-cased keys, keeping values already set.
func addTags(dst, src map[string]string) {
	for k, v := range src {
		k = strings.ToLower(k)
		if _, ok := dst[k]; !ok && strings.TrimSpace(v) != "" {
			dst[k] = strings.TrimSpace(v)
		}
	}
}

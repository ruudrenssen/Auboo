// Package cover prepares Cover images: it extracts pictures embedded in audio
// files and scales images down, caching the results on disk.
package cover

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Cache makes Cover images with ffmpeg and keeps them in Dir.
type Cache struct {
	Dir string
	Bin string // ffmpeg executable; empty means "ffmpeg" on PATH
}

// File returns a path to an image file for the Cover found at src.
//   - embedded: src is an audio file holding the picture;
//   - size: the longest side in pixels, or 0 for the original size.
//
// An image file asked for at its original size is returned as is.
func (c *Cache) File(ctx context.Context, key, src string, embedded bool, size int) (string, error) {
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	if !embedded && size == 0 {
		return src, nil
	}
	name := fmt.Sprintf("%s-%d-%x.jpg", key, size, info.ModTime().UnixNano()^info.Size())
	out := filepath.Join(c.Dir, name)
	if _, err := os.Stat(out); err == nil {
		return out, nil
	}
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return "", err
	}

	args := []string{"-v", "error", "-y", "-i", src, "-map", "0:v:0", "-frames:v", "1"}
	if size > 0 {
		s := strconv.Itoa(size)
		args = append(args, "-vf", "scale='min("+s+",iw)':'min("+s+",ih)':force_original_aspect_ratio=decrease")
	}
	tmp := out + ".tmp"
	args = append(args, "-f", "image2", "-c:v", "mjpeg", "-q:v", "3", tmp)

	bin := c.Bin
	if bin == "" {
		bin = "ffmpeg"
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("ffmpeg cover %s: %w: %s", src, err, strings.TrimSpace(stderr.String()))
	}
	return out, os.Rename(tmp, out)
}

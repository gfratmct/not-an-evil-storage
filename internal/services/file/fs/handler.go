package fs

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Handler struct {
	basePath string
}

func New(basePath string) (*Handler, error) {
	if err := os.MkdirAll(basePath, 0o755); err != nil {
		return nil, err
	}
	return &Handler{basePath: basePath}, nil
}

func (h *Handler) Save(id, filename string, src io.Reader) (string, int64, error) {
	safeName := filepath.Base(filename)
	dirPath := filepath.Join(h.basePath, id)
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return "", 0, err
	}

	fullPath := filepath.Join(dirPath, safeName)
	file, err := os.Create(fullPath)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()

	size, err := io.Copy(file, src)
	if err != nil {
		return "", 0, err
	}
	return fullPath, size, nil
}

func (h *Handler) Open(path string) (*os.File, error) {
	return os.Open(path)
}

func (h *Handler) Delete(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(path)
	if err := os.Remove(parent); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (h *Handler) ReadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", nil
	}
	return string(data), nil
}

// ReadAsBase64 reads a file and returns its content as a base64-encoded string.
// Used to transmit images and other binary files over the internal HTTP API.
func (h *Handler) ReadAsBase64(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read file for base64: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// ExtractVideoFrame uses ffmpeg to extract a representative frame from a video
// (at 10 % of the total duration) and returns it as a base64-encoded JPEG.
// Requires ffmpeg and ffprobe to be available in PATH.
func (h *Handler) ExtractVideoFrame(path string) (string, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return "", fmt.Errorf("ffmpeg not found in PATH: %w", err)
	}

	offset, err := probeOffset(path)
	if err != nil || offset <= 0 {
		offset = 1 // fall back to 1 s in if probing fails
	}

	tmp, err := os.CreateTemp("", "nec-frame-*.jpg")
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	tmp.Close()
	defer os.Remove(tmp.Name())

	cmd := exec.Command(
		"ffmpeg", "-y",
		"-ss", fmt.Sprintf("%.2f", offset),
		"-i", path,
		"-frames:v", "1",
		"-q:v", "2",
		"-vf", "scale=512:-1", // cap at 512 px wide to keep the base64 payload small
		tmp.Name(),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("ffmpeg extract frame: %w\n%s", err, string(out))
	}

	return h.ReadAsBase64(tmp.Name())
}

// probeOffset returns 10 % of the video duration in seconds via ffprobe.
func probeOffset(path string) (float64, error) {
	out, err := exec.Command(
		"ffprobe", "-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		path,
	).Output()
	if err != nil {
		return 0, err
	}
	dur, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0, err
	}
	return dur * 0.10, nil
}

func (h *Handler) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

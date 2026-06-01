// Package file provides a typed HTTP client for the File Service API.
// Import this package whenever another service or the API gateway needs to
// communicate with the file service over HTTP.
package file

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// FileMeta is the metadata record returned by the file service.
type FileMeta struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	MimeType    string    `json:"mime_type"`
	Size        int64     `json:"size"`
	Indexed     bool      `json:"indexed"`
	StoragePath string    `json:"storage_path"`
	CreatedAt   time.Time `json:"created_at"`
}

// FileTextContent is the plain-text content extracted from a file.
// Content is empty (not an error) for binary files.
type FileTextContent struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

// FileMediaData holds a file (or video frame) encoded as base64.
type FileMediaData struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

// UploadResult is returned after a successful upload.
type UploadResult struct {
	ID         string // parsed file ID
	StatusCode int
	RawBody    []byte // original JSON body, forwarded verbatim to the caller
}

// Client is the typed HTTP client for the File Service.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient returns a Client configured for the given base URL.
// If httpClient is nil a default client with a 120 s timeout is used.
func NewClient(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 120 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

// BaseURL returns the configured service base URL.
// Useful for building a reverse proxy that targets the same host.
func (c *Client) BaseURL() string { return c.baseURL }

// Upload forwards a multipart body (and its original headers) to the file
// service and returns the parsed upload result.
func (c *Client) Upload(ctx context.Context, body []byte, headers http.Header) (UploadResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/files/upload", bytes.NewReader(body))
	if err != nil {
		return UploadResult{}, fmt.Errorf("file client upload: build request: %w", err)
	}
	forwardHeaders(req.Header, headers)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return UploadResult{}, fmt.Errorf("file client upload: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return UploadResult{}, fmt.Errorf("file client upload: read response: %w", err)
	}

	result := UploadResult{StatusCode: resp.StatusCode, RawBody: rawBody}
	if resp.StatusCode == http.StatusCreated {
		var parsed struct {
			ID string `json:"id"`
		}
		if jsonErr := json.Unmarshal(rawBody, &parsed); jsonErr != nil {
			return result, fmt.Errorf("file client upload: parse response: %w", jsonErr)
		}
		result.ID = parsed.ID
	}
	return result, nil
}

// GetMeta fetches the metadata for a single file by ID.
func (c *Client) GetMeta(ctx context.Context, id string) (*FileMeta, error) {
	var meta FileMeta
	if err := c.getJSON(ctx, "/v1/files/"+id, &meta); err != nil {
		return nil, fmt.Errorf("file client GetMeta: %w", err)
	}
	return &meta, nil
}

// GetTextContent fetches the extracted plain-text content of a text file.
// Returns an empty Content field for binary files callers should check for this.
func (c *Client) GetTextContent(ctx context.Context, id string) (*FileTextContent, error) {
	var result FileTextContent
	if err := c.getJSON(ctx, "/v1/files/"+id+"/content", &result); err != nil {
		return nil, fmt.Errorf("file client GetTextContent: %w", err)
	}
	return &result, nil
}

// GetBase64 returns the raw bytes of an image file encoded as base64.
// Used when forwarding image data to the vector service for captioning.
func (c *Client) GetBase64(ctx context.Context, id string) (*FileMediaData, error) {
	var result FileMediaData
	if err := c.getJSON(ctx, "/v1/files/"+id+"/base64", &result); err != nil {
		return nil, fmt.Errorf("file client GetBase64: %w", err)
	}
	return &result, nil
}

// GetVideoFrame extracts a representative frame from a video file and returns
// it as base64-encoded JPEG.
func (c *Client) GetVideoFrame(ctx context.Context, id string) (*FileMediaData, error) {
	var result FileMediaData
	if err := c.getJSON(ctx, "/v1/files/"+id+"/frame", &result); err != nil {
		return nil, fmt.Errorf("file client GetVideoFrame: %w", err)
	}
	return &result, nil
}

// ListPending returns all files that have not yet been indexed.
func (c *Client) ListPending(ctx context.Context) ([]*FileMeta, error) {
	var result struct {
		Files []*FileMeta `json:"files"`
	}
	if err := c.getJSON(ctx, "/v1/files/pending", &result); err != nil {
		return nil, fmt.Errorf("file client ListPending: %w", err)
	}
	return result.Files, nil
}

// SetIndexed patches the indexed flag on a file record.
func (c *Client) SetIndexed(ctx context.Context, id string, indexed bool) error {
	payload, _ := json.Marshal(map[string]bool{"indexed": indexed})
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch,
		fmt.Sprintf("%s/v1/files/%s/indexed", c.baseURL, id),
		bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("file client SetIndexed: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("file client SetIndexed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("file client SetIndexed: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// getJSON performs a GET to path and decodes the JSON response into dst.
func (c *Client) getJSON(ctx context.Context, path string, dst interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GET %s: status %d: %s", path, resp.StatusCode, string(body))
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

// forwardHeaders copies request headers from src to dst, skipping HTTP/1.1
// hop-by-hop headers that must not be forwarded to a downstream service.
func forwardHeaders(dst, src http.Header) {
	hopByHop := map[string]bool{
		"Connection": true, "Te": true, "Trailers": true,
		"Transfer-Encoding": true, "Upgrade": true,
	}
	for key, values := range src {
		if hopByHop[key] {
			continue
		}
		for _, v := range values {
			dst.Add(key, v)
		}
	}
}

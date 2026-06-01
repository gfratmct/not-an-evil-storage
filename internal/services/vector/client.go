// Package vector provides a typed HTTP client for the Vector Service API.
// Import this package whenever another service or the API gateway needs to
// communicate with the vector service over HTTP.
package vector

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

// IndexTextRequest is the payload for POST /v1/vectors/index.
type IndexTextRequest struct {
	DocumentID string `json:"document_id"`
	FileName   string `json:"file_name"`
	Content    string `json:"content"`
}

// IndexMediaRequest is the payload for POST /v1/vectors/index-media.
type IndexMediaRequest struct {
	DocumentID string `json:"document_id"`
	FileName   string `json:"file_name"`
	MimeType   string `json:"mime_type"`
	Base64Data string `json:"base64_data"`
}

// IndexMediaResult is the response from POST /v1/vectors/index-media.
type IndexMediaResult struct {
	DocumentID string `json:"document_id"`
	Caption    string `json:"caption"`
	Indexed    bool   `json:"indexed"`
}

// Client is the typed HTTP client for the Vector Service.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient returns a Client configured for the given base URL.
// If httpClient is nil a default client with a 10-minute timeout is used —
// long enough to accommodate CPU-only vision model inference on slow hardware.
func NewClient(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 720 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

// BaseURL returns the configured service base URL.
// Useful for building a reverse proxy that targets the same host.
func (c *Client) BaseURL() string { return c.baseURL }

// IndexText chunks, embeds, and stores a plain-text document in ChromaDB.
func (c *Client) IndexText(ctx context.Context, req IndexTextRequest) error {
	return c.postJSON(ctx, "/v1/vectors/index", req, nil)
}

// IndexMedia captions an image/video frame via the vision model, embeds the
// resulting description, and stores it in ChromaDB.
func (c *Client) IndexMedia(ctx context.Context, req IndexMediaRequest) (*IndexMediaResult, error) {
	var result IndexMediaResult
	if err := c.postJSON(ctx, "/v1/vectors/index-media", req, &result); err != nil {
		return nil, fmt.Errorf("vector client IndexMedia: %w", err)
	}
	return &result, nil
}

// postJSON marshals payload as JSON, POSTs it to path, and (when dst != nil)
// decodes the response JSON into dst.
func (c *Client) postJSON(ctx context.Context, path string, payload, dst interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("vector client: marshal %s: %w", path, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("vector client: build request %s: %w", path, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("vector client: POST %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("vector client: POST %s: status %d: %s", path, resp.StatusCode, string(respBody))
	}

	if dst != nil {
		if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
			return fmt.Errorf("vector client: decode response %s: %w", path, err)
		}
	}
	return nil
}

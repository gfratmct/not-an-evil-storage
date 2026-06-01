package ollama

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

type Client struct {
	baseURL     string
	embedModel  string
	llmModel    string
	visionModel string
	httpClient  *http.Client
}

func New(baseURL, embedModel, llmModel, visionModel string, timeout time.Duration) *Client {
	return &Client{
		baseURL:     strings.TrimRight(baseURL, "/"),
		embedModel:  embedModel,
		llmModel:    llmModel,
		visionModel: visionModel,
		httpClient:  &http.Client{Timeout: timeout},
	}
}

func (c *Client) Embed(ctx context.Context, text string) ([]float64, error) {
	payload := map[string]string{
		"model":  c.embedModel,
		"prompt": text,
	}

	resp, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/embeddings", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("embed text: status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode embedding response: %w", err)
	}
	return result.Embedding, nil
}

func (c *Client) Generate(ctx context.Context, prompt, system string) (string, error) {
	payload := map[string]interface{}{
		"model":  c.llmModel,
		"prompt": prompt,
		"system": system,
		"stream": false,
	}

	resp, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/generate", payload)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("generate text: status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Response string `json:"response"`
		Done     bool   `json:"done"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode generate response: %w", err)
	}
	return result.Response, nil
}

func (c *Client) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/tags", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ping ollama: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// DescribeImage sends a base64-encoded image to the Ollama vision model and
// returns a natural-language description (caption) of the image content.
func (c *Client) DescribeImage(ctx context.Context, base64Image string) (string, error) {
	payload := map[string]interface{}{
		"model": c.visionModel,
		"prompt": "Describe this image in detail. " +
			"List all visible objects, people, animals, text, colors, setting, and the overall mood or activity. " +
			"Be thorough this description will be used for search indexing.",
		"images": []string{base64Image},
		"stream": false,
	}

	resp, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/generate", payload)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("describe image: status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode describe response: %w", err)
	}
	return result.Response, nil
}

func (c *Client) doJSON(ctx context.Context, method, url string, payload interface{}) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	return resp, nil
}

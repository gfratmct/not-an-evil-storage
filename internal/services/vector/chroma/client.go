package chroma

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
	baseURL    string
	collection string
	httpClient *http.Client
}

type AddRequest struct {
	IDs        []string            `json:"ids"`
	Embeddings [][]float64         `json:"embeddings"`
	Documents  []string            `json:"documents"`
	Metadatas  []map[string]string `json:"metadatas"`
}

type QueryResult struct {
	IDs       [][]string            `json:"ids"`
	Documents [][]string            `json:"documents"`
	Distances [][]float64           `json:"distances"`
	Metadatas [][]map[string]string `json:"metadatas"`
}

type GetResult struct {
	IDs       []string            `json:"ids"`
	Documents []string            `json:"documents"`
	Metadatas []map[string]string `json:"metadatas"`
}

func New(baseURL, collection string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		collection: collection,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *Client) EnsureCollection(ctx context.Context) error {
	payload := map[string]interface{}{
		"name": c.collection,
		"metadata": map[string]string{
			"hnsw:space": "cosine",
		},
	}

	resp, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/v1/collections", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusConflict {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("ensure collection: status %d: %s", resp.StatusCode, string(body))
}

func (c *Client) Add(ctx context.Context, req AddRequest) error {
	resp, err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("%s/api/v1/collections/%s/add", c.baseURL, c.collection), req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("add vectors: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *Client) Query(ctx context.Context, embedding []float64, nResults int) (*QueryResult, error) {
	return c.query(ctx, embedding, nResults, nil)
}

func (c *Client) QueryWhere(ctx context.Context, embedding []float64, nResults int, where map[string]string) (*QueryResult, error) {
	return c.query(ctx, embedding, nResults, where)
}

func (c *Client) DeleteByDocumentID(ctx context.Context, documentID string) error {
	payload := map[string]interface{}{
		"where": map[string]string{
			"document_id": documentID,
		},
	}

	resp, err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("%s/api/v1/collections/%s/delete", c.baseURL, c.collection), payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete vectors: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *Client) GetCollection(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/v1/collections/%s", c.baseURL, c.collection), nil)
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
		return fmt.Errorf("get collection: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *Client) Get(ctx context.Context, documentID string) (*GetResult, error) {
	payload := map[string]interface{}{
		"where": map[string]string{
			"document_id": documentID,
		},
	}

	resp, err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("%s/api/v1/collections/%s/get", c.baseURL, c.collection), payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get vectors: status %d: %s", resp.StatusCode, string(body))
	}

	var result GetResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode get vectors: %w", err)
	}
	return &result, nil
}

func (c *Client) query(ctx context.Context, embedding []float64, nResults int, where map[string]string) (*QueryResult, error) {
	payload := map[string]interface{}{
		"query_embeddings": [][]float64{embedding},
		"n_results":        nResults,
	}
	if len(where) > 0 {
		payload["where"] = where
	}

	resp, err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("%s/api/v1/collections/%s/query", c.baseURL, c.collection), payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("query vectors: status %d: %s", resp.StatusCode, string(body))
	}

	var result QueryResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode query result: %w", err)
	}
	return &result, nil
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

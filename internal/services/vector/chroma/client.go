package chroma

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Client struct {
	baseURL      string
	collection   string
	tenant       string
	database     string
	collectionID string
	mu           sync.RWMutex
	httpClient   *http.Client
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

type collectionResponse struct {
	ID string `json:"id"`
}

func New(baseURL, collection, tenant, database string, timeout time.Duration) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		collection: collection,
		tenant:     tenant,
		database:   database,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Bootstrap ensures the tenant, database, and collection all exist in order.
// It is the single entry-point to call at startup.
func (c *Client) Bootstrap(ctx context.Context) error {
	if err := c.EnsureTenant(ctx); err != nil {
		return fmt.Errorf("bootstrap tenant: %w", err)
	}
	if err := c.EnsureDatabase(ctx); err != nil {
		return fmt.Errorf("bootstrap database: %w", err)
	}
	if err := c.EnsureCollection(ctx); err != nil {
		return fmt.Errorf("bootstrap collection: %w", err)
	}
	return nil
}

// EnsureTenant creates the tenant if it does not already exist.
// Uses GET-then-POST to avoid relying on a specific conflict status code;
// self-hosted Chroma returns 500 (not 409) for duplicate tenants.
func (c *Client) EnsureTenant(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/api/v2/tenants/%s", c.baseURL, c.tenant), nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("check tenant: unexpected status %d", resp.StatusCode)
	}

	resp2, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/v2/tenants",
		map[string]string{"name": c.tenant})
	if err != nil {
		return err
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK && resp2.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp2.Body)
		return fmt.Errorf("create tenant: status %d: %s", resp2.StatusCode, string(body))
	}
	return nil
}

// EnsureDatabase creates the database under the tenant if it does not already exist.
// Uses GET-then-POST for the same reason as EnsureTenant.
func (c *Client) EnsureDatabase(ctx context.Context) error {
	getURL := fmt.Sprintf("%s/api/v2/tenants/%s/databases/%s", c.baseURL, c.tenant, c.database)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, getURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("check database: unexpected status %d", resp.StatusCode)
	}

	postURL := fmt.Sprintf("%s/api/v2/tenants/%s/databases", c.baseURL, c.tenant)
	resp2, err := c.doJSON(ctx, http.MethodPost, postURL,
		map[string]string{"name": c.database})
	if err != nil {
		return err
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK && resp2.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp2.Body)
		return fmt.Errorf("create database: status %d: %s", resp2.StatusCode, string(body))
	}
	return nil
}

// collectionsURL returns the base path for collection-level operations.
func (c *Client) collectionsURL() string {
	return fmt.Sprintf("%s/api/v2/tenants/%s/databases/%s/collections", c.baseURL, c.tenant, c.database)
}

// collectionURL returns the path for a specific collection, using its UUID.
// If the UUID is not yet cached it runs Bootstrap (idempotent) to resolve it.
func (c *Client) collectionURL(ctx context.Context) (string, error) {
	c.mu.RLock()
	id := c.collectionID
	c.mu.RUnlock()
	if id == "" {
		if err := c.Bootstrap(ctx); err != nil {
			return "", fmt.Errorf("resolve collection UUID: %w", err)
		}
		c.mu.RLock()
		id = c.collectionID
		c.mu.RUnlock()
	}
	return fmt.Sprintf("%s/%s", c.collectionsURL(), id), nil
}

func (c *Client) EnsureCollection(ctx context.Context) error {
	payload := map[string]interface{}{
		"name":           c.collection,
		"get_or_create":  true,
		"configuration": map[string]interface{}{
			"hnsw": map[string]string{
				"space": "cosine",
			},
		},
	}

	resp, err := c.doJSON(ctx, http.MethodPost, c.collectionsURL(), payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ensure collection: status %d: %s", resp.StatusCode, string(body))
	}

	var col collectionResponse
	if err := json.NewDecoder(resp.Body).Decode(&col); err != nil {
		return fmt.Errorf("decode ensure collection response: %w", err)
	}
	if col.ID == "" {
		return fmt.Errorf("ensure collection: response missing collection ID")
	}

	c.mu.Lock()
	c.collectionID = col.ID
	c.mu.Unlock()
	return nil
}

func (c *Client) Add(ctx context.Context, req AddRequest) error {
	colURL, err := c.collectionURL(ctx)
	if err != nil {
		return err
	}

	resp, err := c.doJSON(ctx, http.MethodPost, colURL+"/add", req)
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
	colURL, err := c.collectionURL(ctx)
	if err != nil {
		return err
	}

	payload := map[string]interface{}{
		"where": map[string]string{
			"document_id": documentID,
		},
	}

	resp, err := c.doJSON(ctx, http.MethodPost, colURL+"/delete", payload)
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
	// The API accepts a name or UUID as the path segment.
	c.mu.RLock()
	id := c.collectionID
	c.mu.RUnlock()

	// Use the stored UUID if available, otherwise resolve by name.
	lookup := id
	if lookup == "" {
		lookup = c.collection
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/%s", c.collectionsURL(), lookup), nil)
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

	var col collectionResponse
	if err := json.NewDecoder(resp.Body).Decode(&col); err != nil {
		return fmt.Errorf("decode get collection response: %w", err)
	}
	if col.ID != "" {
		c.mu.Lock()
		c.collectionID = col.ID
		c.mu.Unlock()
	}
	return nil
}

func (c *Client) Get(ctx context.Context, documentID string) (*GetResult, error) {
	colURL, err := c.collectionURL(ctx)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"where": map[string]string{
			"document_id": documentID,
		},
	}

	resp, err := c.doJSON(ctx, http.MethodPost, colURL+"/get", payload)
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
	colURL, err := c.collectionURL(ctx)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"query_embeddings": [][]float64{embedding},
		"n_results":        nResults,
	}
	if len(where) > 0 {
		payload["where"] = where
	}

	resp, err := c.doJSON(ctx, http.MethodPost, colURL+"/query", payload)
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

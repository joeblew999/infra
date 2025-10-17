package pbclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client wraps an HTTP client for PocketBase REST API.
// This prevents PocketBase SDK code from spreading throughout the codebase.
//
// Architecture Note:
//   - services/pocketbase/ runs PocketBase as an embedded service
//   - pkg/shared/pbclient/ is the HTTP client for CONNECTING to PocketBase
//   - This client uses PocketBase's REST API, not embedded instance
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string // admin auth token
}

// New creates a new PocketBase HTTP client connected to the specified URL.
//
// Example:
//
//	client, err := pbclient.New(ctx, "http://127.0.0.1:8090")
//	if err != nil {
//	    return err
//	}
//	defer client.Close()
func New(ctx context.Context, baseURL string) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("pocketbase URL cannot be empty")
	}

	// Remove trailing slash
	baseURL = strings.TrimSuffix(baseURL, "/")

	client := &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	return client, nil
}

// Close closes the client and releases resources.
func (c *Client) Close() error {
	// HTTP client doesn't need explicit cleanup
	return nil
}

// URL returns the PocketBase server URL.
func (c *Client) URL() string {
	return c.baseURL
}

// SetToken sets the authentication token for API requests.
// This can be an admin token or user token.
func (c *Client) SetToken(token string) {
	c.token = token
}

// Collection returns a collection helper for the specified collection name.
// This provides a fluent API for common CRUD operations.
//
// Example:
//
//	records, err := client.Collection("users").List(ctx, "", 1, 100)
func (c *Client) Collection(name string) *Collection {
	return &Collection{
		client: c,
		name:   name,
	}
}

// Health checks if the PocketBase server is reachable and healthy.
func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/health", nil)
	if err != nil {
		return fmt.Errorf("create health request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}

	return nil
}

// AuthenticateAdmin authenticates as a PocketBase admin and stores the token.
// This is required for accessing protected collections like "secrets".
func (c *Client) AuthenticateAdmin(ctx context.Context, email, password string) error {
	body := map[string]interface{}{
		"identity": email,
		"password": password,
	}

	resp, err := c.doRequest(ctx, "POST", "/api/admins/auth-with-password", body)
	if err != nil {
		return fmt.Errorf("admin auth request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("admin auth failed (%d): %s", resp.StatusCode, bodyBytes)
	}

	var result struct {
		Token string `json:"token"`
		Admin struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"admin"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode auth response: %w", err)
	}

	if result.Token == "" {
		return fmt.Errorf("auth response missing token")
	}

	c.token = result.Token
	return nil
}

// IsAuthenticated returns true if the client has an auth token.
func (c *Client) IsAuthenticated() bool {
	return c.token != ""
}

// doRequest performs an HTTP request with authentication.
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.token != "" {
		req.Header.Set("Authorization", c.token)
	}

	return c.httpClient.Do(req)
}

// Collection provides a fluent API for working with PocketBase collections.
type Collection struct {
	client *Client
	name   string
}

// Name returns the collection name.
func (c *Collection) Name() string {
	return c.name
}

// Get retrieves a single record by ID.
func (c *Collection) Get(ctx context.Context, id string) (map[string]interface{}, error) {
	path := fmt.Sprintf("/api/collections/%s/records/%s", c.name, id)
	resp, err := c.client.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get record failed (%d): %s", resp.StatusCode, body)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result, nil
}

// Create creates a new record in the collection.
func (c *Collection) Create(ctx context.Context, data map[string]interface{}) (string, error) {
	path := fmt.Sprintf("/api/collections/%s/records", c.name)
	resp, err := c.client.doRequest(ctx, "POST", path, data)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("create record failed (%d): %s", resp.StatusCode, body)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	id, ok := result["id"].(string)
	if !ok {
		return "", fmt.Errorf("response missing 'id' field")
	}

	return id, nil
}

// Update updates an existing record by ID.
func (c *Collection) Update(ctx context.Context, id string, data map[string]interface{}) error {
	path := fmt.Sprintf("/api/collections/%s/records/%s", c.name, id)
	resp, err := c.client.doRequest(ctx, "PATCH", path, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("update record failed (%d): %s", resp.StatusCode, body)
	}

	return nil
}

// Delete deletes a record by ID.
func (c *Collection) Delete(ctx context.Context, id string) error {
	path := fmt.Sprintf("/api/collections/%s/records/%s", c.name, id)
	resp, err := c.client.doRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete record failed (%d): %s", resp.StatusCode, body)
	}

	return nil
}

// ListResult holds the paginated list response from PocketBase.
type ListResult struct {
	Page       int                      `json:"page"`
	PerPage    int                      `json:"perPage"`
	TotalItems int                      `json:"totalItems"`
	TotalPages int                      `json:"totalPages"`
	Items      []map[string]interface{} `json:"items"`
}

// List lists all records in the collection with optional filtering.
// filter uses PocketBase filter syntax: https://pocketbase.io/docs/api-rules-and-filters/
func (c *Collection) List(ctx context.Context, filter string, page int, perPage int) (*ListResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 100
	}

	query := url.Values{}
	if filter != "" {
		query.Set("filter", filter)
	}
	query.Set("page", fmt.Sprintf("%d", page))
	query.Set("perPage", fmt.Sprintf("%d", perPage))

	path := fmt.Sprintf("/api/collections/%s/records?%s", c.name, query.Encode())
	resp, err := c.client.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list records failed (%d): %s", resp.StatusCode, body)
	}

	var result ListResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result, nil
}

// GetFirstListItem is a helper that fetches the first matching record.
// Returns nil if no records match the filter.
func (c *Collection) GetFirstListItem(ctx context.Context, filter string) (map[string]interface{}, error) {
	result, err := c.List(ctx, filter, 1, 1)
	if err != nil {
		return nil, err
	}

	if len(result.Items) == 0 {
		return nil, nil
	}

	return result.Items[0], nil
}

// NOTE: Intentionally not implementing everything PocketBase can do.
// Add methods as needed when patterns emerge. This keeps the API small
// and focused on actual use cases rather than theoretical completeness.

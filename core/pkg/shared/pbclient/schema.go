package pbclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CollectionSchema represents a PocketBase collection schema.
type CollectionSchema struct {
	Name   string              `json:"name"`
	Type   string              `json:"type"` // "base", "auth", "view"
	Schema []CollectionField   `json:"schema"`
	Indexes []string           `json:"indexes,omitempty"`
	ListRule   *string         `json:"listRule,omitempty"`
	ViewRule   *string         `json:"viewRule,omitempty"`
	CreateRule *string         `json:"createRule,omitempty"`
	UpdateRule *string         `json:"updateRule,omitempty"`
	DeleteRule *string         `json:"deleteRule,omitempty"`
}

// CollectionField represents a field in a collection schema.
type CollectionField struct {
	Name     string                 `json:"name"`
	Type     string                 `json:"type"` // "text", "number", "bool", "email", "url", "date", "select", "json", "file", "relation"
	Required bool                   `json:"required,omitempty"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

// EnsureCollection creates or updates a collection with the given schema.
// Returns true if the collection was created, false if it already existed.
func (c *Client) EnsureCollection(ctx context.Context, schema CollectionSchema) (bool, error) {
	if !c.IsAuthenticated() {
		return false, fmt.Errorf("must be authenticated as admin to manage collections")
	}

	// Check if collection exists
	existing, err := c.getCollection(ctx, schema.Name)
	if err != nil {
		return false, fmt.Errorf("check existing collection: %w", err)
	}

	if existing != nil {
		// Collection exists, could update it here if needed
		return false, nil
	}

	// Create new collection
	resp, err := c.doRequest(ctx, "POST", "/api/collections", schema)
	if err != nil {
		return false, fmt.Errorf("create collection request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("create collection failed (%d): %s", resp.StatusCode, body)
	}

	return true, nil
}

// getCollection fetches a collection by name. Returns nil if not found.
func (c *Client) getCollection(ctx context.Context, name string) (map[string]interface{}, error) {
	resp, err := c.doRequest(ctx, "GET", "/api/collections/"+name, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get collection failed (%d): %s", resp.StatusCode, body)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode collection: %w", err)
	}

	return result, nil
}

// SecretsCollectionSchema returns the schema for the "secrets" collection.
// This collection stores encrypted key-value secrets for users/services.
func SecretsCollectionSchema() CollectionSchema {
	// Admin-only access by default (secure)
	adminOnly := "@request.auth.id != '' && @request.auth.collectionName = '_superusers'"

	return CollectionSchema{
		Name: "secrets",
		Type: "base",
		Schema: []CollectionField{
			{
				Name:     "user_id",
				Type:     "text",
				Required: true,
				Options: map[string]interface{}{
					"min": 1,
					"max": 255,
				},
			},
			{
				Name:     "key",
				Type:     "text",
				Required: true,
				Options: map[string]interface{}{
					"min": 1,
					"max": 500,
				},
			},
			{
				Name:     "value",
				Type:     "text",
				Required: true,
				Options: map[string]interface{}{
					"max": 10000, // Encrypted secrets can be large
				},
			},
		},
		// Unique index on (user_id, key) to prevent duplicates
		Indexes: []string{
			"CREATE UNIQUE INDEX idx_secrets_user_key ON secrets (user_id, key)",
		},
		// Admin-only access for security
		ListRule:   &adminOnly,
		ViewRule:   &adminOnly,
		CreateRule: &adminOnly,
		UpdateRule: &adminOnly,
		DeleteRule: &adminOnly,
	}
}

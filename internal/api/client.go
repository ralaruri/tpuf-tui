package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const baseURL = "https://api.turbopuffer.com"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient() (*Client, error) {
	apiKey := os.Getenv("TURBOPUFFER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("TURBOPUFFER_API_KEY environment variable not set")
	}

	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (c *Client) doRequest(method, path string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, baseURL+path, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(data))
	}

	return data, nil
}

type Namespace struct {
	ID            string `json:"id"`
	ApproxCount   int64  `json:"approx_count"`
	Dimensions    int    `json:"dimensions"`
	CreatedAt     string `json:"created_at,omitempty"`
}

type NamespacesResponse struct {
	Namespaces []Namespace `json:"namespaces"`
	NextCursor string      `json:"next_cursor,omitempty"`
}

func (c *Client) ListNamespaces(cursor string) (*NamespacesResponse, error) {
	path := "/v1/namespaces"
	if cursor != "" {
		path += "?cursor=" + cursor
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var resp NamespacesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

type Document struct {
	ID         interface{}            `json:"id"`
	Vector     []float64              `json:"vector,omitempty"`
	Attributes map[string]interface{} `json:"-"` // Populated by custom unmarshaler
	Dist       float64                `json:"$dist,omitempty"`
}

// UnmarshalJSON custom unmarshaler to capture top-level attributes
func (d *Document) UnmarshalJSON(data []byte) error {
	// First unmarshal into a map to get all fields
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// Extract known fields
	if id, ok := raw["id"]; ok {
		d.ID = id
	}
	if dist, ok := raw["$dist"].(float64); ok {
		d.Dist = dist
	}
	if vec, ok := raw["vector"].([]interface{}); ok {
		d.Vector = make([]float64, len(vec))
		for i, v := range vec {
			if f, ok := v.(float64); ok {
				d.Vector[i] = f
			}
		}
	}

	// All other fields go into Attributes
	d.Attributes = make(map[string]interface{})
	for k, v := range raw {
		if k != "id" && k != "vector" && k != "$dist" {
			d.Attributes[k] = v
		}
	}

	return nil
}

type VectorsResponse struct {
	Rows       []Document `json:"rows"`
	NextCursor string     `json:"next_cursor,omitempty"`
}

func (c *Client) ListVectors(namespace, cursor string) (*VectorsResponse, error) {
	// Use the v2 query API to list vectors ordered by ID
	path := fmt.Sprintf("/v2/namespaces/%s/query", namespace)

	// Build query request - order by ID ascending to list all vectors
	queryReq := map[string]interface{}{
		"rank_by":            []interface{}{"id", "asc"},
		"top_k":              100,
		"include_attributes": true,
	}

	// Handle pagination via ID filter
	if cursor != "" {
		queryReq["filters"] = []interface{}{"id", "Gt", cursor}
	}

	body, err := json.Marshal(queryReq)
	if err != nil {
		return nil, err
	}

	data, err := c.doRequest("POST", path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var resp VectorsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	// Set next cursor to last ID if we got results
	if len(resp.Rows) > 0 {
		lastID := resp.Rows[len(resp.Rows)-1].ID
		if id, ok := lastID.(string); ok {
			resp.NextCursor = id
		} else if id, ok := lastID.(float64); ok {
			resp.NextCursor = fmt.Sprintf("%v", id)
		}
	}

	return &resp, nil
}

type NamespaceInfo struct {
	ApproxCount int64  `json:"approx_count"`
	Dimensions  int    `json:"dimensions"`
}

func (c *Client) GetNamespaceInfo(namespace string) (*NamespaceInfo, error) {
	data, err := c.doRequest("HEAD", fmt.Sprintf("/v1/namespaces/%s", namespace), nil)
	if err != nil {
		// HEAD might not return body, try GET
		data, err = c.doRequest("GET", fmt.Sprintf("/v1/namespaces/%s?top_k=0", namespace), nil)
		if err != nil {
			return nil, err
		}
	}

	var info NamespaceInfo
	if len(data) > 0 {
		json.Unmarshal(data, &info)
	}
	return &info, nil
}

package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const baseURL = "https://api.turbopuffer.com/v1"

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
	path := "/namespaces"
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
	Attributes map[string]interface{} `json:"attributes,omitempty"`
	Dist       float64                `json:"dist,omitempty"`
}

type VectorsResponse struct {
	Vectors    []Document `json:"vectors"`
	NextCursor string     `json:"next_cursor,omitempty"`
}

func (c *Client) ListVectors(namespace, cursor string) (*VectorsResponse, error) {
	path := fmt.Sprintf("/namespaces/%s", namespace)
	if cursor != "" {
		path += "?cursor=" + cursor
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var resp VectorsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

type NamespaceInfo struct {
	ApproxCount int64  `json:"approx_count"`
	Dimensions  int    `json:"dimensions"`
}

func (c *Client) GetNamespaceInfo(namespace string) (*NamespaceInfo, error) {
	data, err := c.doRequest("HEAD", fmt.Sprintf("/namespaces/%s", namespace), nil)
	if err != nil {
		// HEAD might not return body, try GET
		data, err = c.doRequest("GET", fmt.Sprintf("/namespaces/%s?top_k=0", namespace), nil)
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

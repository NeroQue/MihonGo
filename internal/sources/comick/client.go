package comick

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

const (
	apiURL     = "https://api.comick.io/v1.0"
	apiTimeout = 30 * time.Second
)

type Client struct {
	httpClient *http.Client
	userAgent  string
}

// NewClient creates a new Comick API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: apiTimeout,
		},
		userAgent: "MihonGo/1.0 (https://github.com/NeroQue/MihonGo)",
	}
}

// doRequest performs an HTTP request and decodes the JSON response
func (c *Client) doRequest(ctx context.Context, method, url string, body io.Reader, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Cache-Control", "max-age=0")

	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
		req.Header.Set("Content-Type", "application/json")
	}

	// Log the request for debugging
	log.Printf("Making request to: %s", url)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Log the response status
	log.Printf("Response status: %d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("Error response body: %s", string(bodyBytes))
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// get performs a GET request to the Comick API
func (c *Client) get(ctx context.Context, path string, params map[string]string, result interface{}) error {
	baseURL := apiURL + path

	// Properly encode query parameters
	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Set(k, v)
		}
		baseURL += "?" + values.Encode()
	}

	return c.doRequest(ctx, http.MethodGet, baseURL, nil, result)
}

// logError logs an error with context
func (c *Client) logError(err error, context string) {
	log.Printf("Comick client error (%s): %v", context, err)
}

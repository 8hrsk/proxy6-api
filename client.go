package proxy6

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const defaultBaseURL = "https://proxy6.net/api"

// Client is the proxy6.net API client.
// It includes built-in rate limiting (3 requests per second) to comply
// with proxy6.net API limits.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	// Rate limiter fields.
	rateMu      sync.Mutex
	lastRequest time.Time
	minInterval time.Duration // minimum interval between requests
}

// NewClient creates a new proxy6.net API client.
//
// apiKey is required. Additional configuration can be provided via
// functional options such as WithHTTPProxy or WithSOCKS5Proxy.
//
// The client enforces a rate limit of 3 requests per second to comply
// with proxy6.net API restrictions.
//
//	client, err := proxy6.NewClient("your-api-key")
//	client, err := proxy6.NewClient("your-api-key", proxy6.WithHTTPProxy("http://proxy:8080"))
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("proxy6: API key must not be empty")
	}

	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		minInterval: 334 * time.Millisecond, // ~3 requests per second
	}

	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	return c, nil
}

// rateLimit ensures we don't exceed the API rate limit.
func (c *Client) rateLimit() {
	c.rateMu.Lock()
	defer c.rateMu.Unlock()

	now := time.Now()
	elapsed := now.Sub(c.lastRequest)
	if elapsed < c.minInterval {
		time.Sleep(c.minInterval - elapsed)
	}
	c.lastRequest = time.Now()
}

// do performs an API request to the given method with the provided query
// parameters and decodes the JSON response into result.
func (c *Client) do(method string, params url.Values, result any) error {
	c.rateLimit()

	reqURL := fmt.Sprintf("%s/%s/%s", c.baseURL, c.apiKey, method)
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}

	resp, err := c.httpClient.Get(reqURL)
	if err != nil {
		return fmt.Errorf("proxy6: request to %s failed: %w", method, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("proxy6: reading response from %s failed: %w", method, err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("proxy6: unexpected HTTP status %d from %s", resp.StatusCode, method)
	}

	// First, check if the API returned an error.
	var base baseResponse
	if err := json.Unmarshal(body, &base); err != nil {
		return fmt.Errorf("proxy6: failed to decode response from %s: %w", method, err)
	}

	if base.Status == "no" {
		return &APIError{
			ErrorID: base.ErrorID,
			Message: base.Error,
		}
	}

	// Decode the full response into the caller's struct.
	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("proxy6: failed to decode response from %s: %w", method, err)
	}

	return nil
}

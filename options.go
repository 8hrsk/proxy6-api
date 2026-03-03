package proxy6

import (
	"fmt"
	"net/http"
	"net/url"

	"golang.org/x/net/proxy"
)

// Option is a functional option for configuring the Client.
type Option func(*Client) error

// WithHTTPClient sets a custom http.Client for the Client.
// This allows full control over timeouts, transports, and TLS settings.
func WithHTTPClient(c *http.Client) Option {
	return func(client *Client) error {
		client.httpClient = c
		return nil
	}
}

// WithBaseURL overrides the default API base URL.
// Useful for testing against a mock server.
func WithBaseURL(baseURL string) Option {
	return func(client *Client) error {
		client.baseURL = baseURL
		return nil
	}
}

// WithHTTPProxy sets an HTTP or HTTPS proxy for the underlying transport.
// The proxyURL should be in the format "http://host:port" or "https://host:port".
// This is useful for calling the API from regions where proxy6.net is blocked.
func WithHTTPProxy(proxyURL string) Option {
	return func(client *Client) error {
		parsed, err := url.Parse(proxyURL)
		if err != nil {
			return fmt.Errorf("proxy6: invalid HTTP proxy URL %q: %w", proxyURL, err)
		}
		transport := &http.Transport{
			Proxy: http.ProxyURL(parsed),
		}
		client.httpClient.Transport = transport
		return nil
	}
}

// WithSOCKS5Proxy sets a SOCKS5 proxy for the underlying transport.
// The addr should be in the format "host:port".
// Optional auth can be provided as user and password.
func WithSOCKS5Proxy(addr string, user, password string) Option {
	return func(client *Client) error {
		var auth *proxy.Auth
		if user != "" {
			auth = &proxy.Auth{
				User:     user,
				Password: password,
			}
		}
		dialer, err := proxy.SOCKS5("tcp", addr, auth, proxy.Direct)
		if err != nil {
			return fmt.Errorf("proxy6: failed to create SOCKS5 dialer: %w", err)
		}
		transport := &http.Transport{
			Dial: dialer.Dial,
		}
		client.httpClient.Transport = transport
		return nil
	}
}

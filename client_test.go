package proxy6

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestClient creates a Client pointed at the given test server.
func newTestClient(t *testing.T, server *httptest.Server) *Client {
	t.Helper()
	c, err := NewClient("test-api-key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	return c
}

// newMockServer creates a test HTTP server that serves the given response
// body when the URL path contains the expected method name.
func newMockServer(t *testing.T, expectedMethod string, responseBody any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, expectedMethod) {
			t.Errorf("unexpected path: %s, expected to contain %s", r.URL.Path, expectedMethod)
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(responseBody); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
}

// --- NewClient tests ---

func TestNewClient_EmptyAPIKey(t *testing.T) {
	_, err := NewClient("")
	if err == nil {
		t.Fatal("expected error for empty API key, got nil")
	}
}

func TestNewClient_ValidAPIKey(t *testing.T) {
	c, err := NewClient("test-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.apiKey != "test-key" {
		t.Errorf("expected apiKey %q, got %q", "test-key", c.apiKey)
	}
	if c.baseURL != defaultBaseURL {
		t.Errorf("expected baseURL %q, got %q", defaultBaseURL, c.baseURL)
	}
}

func TestNewClient_WithBaseURL(t *testing.T) {
	c, err := NewClient("test-key", WithBaseURL("http://localhost:9999"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != "http://localhost:9999" {
		t.Errorf("expected baseURL %q, got %q", "http://localhost:9999", c.baseURL)
	}
}

// --- URL construction test ---

func TestURLConstruction(t *testing.T) {
	var capturedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":  "yes",
			"user_id": "1",
			"balance": "10",
			"count":   5,
		})
	}))
	defer server.Close()

	c := newTestClient(t, server)
	_, _ = c.GetCount("us", IPv4)

	expected := "/test-api-key/getcount"
	if capturedPath != expected {
		t.Errorf("expected path %q, got %q", expected, capturedPath)
	}
}

// --- API error handling test ---

func TestAPIErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":   "no",
			"error_id": 100,
			"error":    "Error key",
		})
	}))
	defer server.Close()

	c := newTestClient(t, server)
	_, err := c.GetCount("us", IPv4)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.ErrorID != 100 {
		t.Errorf("expected ErrorID 100, got %d", apiErr.ErrorID)
	}
	if apiErr.Message != "Error key" {
		t.Errorf("expected message %q, got %q", "Error key", apiErr.Message)
	}
}

// --- HTTP error handling test ---

func TestHTTPErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}))
	defer server.Close()

	c := newTestClient(t, server)
	_, err := c.GetCount("us", IPv4)
	if err == nil {
		t.Fatal("expected error for 500 status, got nil")
	}
}

// --- GetPrice tests ---

func TestGetPrice_Success(t *testing.T) {
	server := newMockServer(t, "getprice", map[string]any{
		"status":       "yes",
		"user_id":      "1",
		"balance":      "48.80",
		"currency":     "RUB",
		"price":        1800,
		"price_single": 0.6,
		"period":       30,
		"count":        100,
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.GetPrice(100, 30, IPv6)
	if err != nil {
		t.Fatalf("GetPrice failed: %v", err)
	}
	if resp.Price != 1800 {
		t.Errorf("expected price 1800, got %v", resp.Price)
	}
	if resp.PriceSingle != 0.6 {
		t.Errorf("expected price_single 0.6, got %v", resp.PriceSingle)
	}
	if resp.Count != 100 {
		t.Errorf("expected count 100, got %d", resp.Count)
	}
}

func TestGetPrice_InvalidCount(t *testing.T) {
	c, _ := NewClient("test-key")
	_, err := c.GetPrice(0, 30, IPv4)
	if err == nil {
		t.Fatal("expected error for zero count")
	}
}

func TestGetPrice_InvalidPeriod(t *testing.T) {
	c, _ := NewClient("test-key")
	_, err := c.GetPrice(10, -1, IPv4)
	if err == nil {
		t.Fatal("expected error for negative period")
	}
}

// --- GetCount tests ---

func TestGetCount_Success(t *testing.T) {
	server := newMockServer(t, "getcount", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  "48.80",
		"currency": "RUB",
		"count":    971,
	})
	defer server.Close()

	c := newTestClient(t, server)
	count, err := c.GetCount("ru", IPv4)
	if err != nil {
		t.Fatalf("GetCount failed: %v", err)
	}
	if count != 971 {
		t.Errorf("expected count 971, got %d", count)
	}
}

// --- GetCountry tests ---

func TestGetCountry_Success(t *testing.T) {
	server := newMockServer(t, "getcountry", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  "48.80",
		"currency": "RUB",
		"list":     []string{"ru", "ua", "us"},
	})
	defer server.Close()

	c := newTestClient(t, server)
	countries, err := c.GetCountry(IPv4)
	if err != nil {
		t.Fatalf("GetCountry failed: %v", err)
	}
	if len(countries) != 3 {
		t.Errorf("expected 3 countries, got %d", len(countries))
	}
}

// --- GetProxy tests ---

func TestGetProxy_Success(t *testing.T) {
	server := newMockServer(t, "getproxy", map[string]any{
		"status":     "yes",
		"user_id":    "1",
		"balance":    "48.80",
		"currency":   "RUB",
		"list_count": 1,
		"list": map[string]any{
			"11": map[string]any{
				"id":      "11",
				"ip":      "2a00::330",
				"host":    "185.22.134.250",
				"port":    "7330",
				"user":    "user1",
				"pass":    "pass1",
				"type":    "http",
				"country": "ru",
				"active":  "1",
			},
		},
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.GetProxy(GetProxyParams{State: StateActive})
	if err != nil {
		t.Fatalf("GetProxy failed: %v", err)
	}
	if resp.ListCount != 1 {
		t.Errorf("expected list_count 1, got %d", resp.ListCount)
	}
	proxy, ok := resp.List["11"]
	if !ok {
		t.Fatal("expected proxy with ID 11 in list")
	}
	if proxy.Host != "185.22.134.250" {
		t.Errorf("expected host 185.22.134.250, got %s", proxy.Host)
	}
}

// --- SetType tests ---

func TestSetType_Success(t *testing.T) {
	server := newMockServer(t, "settype", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  "48.80",
		"currency": "RUB",
	})
	defer server.Close()

	c := newTestClient(t, server)
	err := c.SetType([]string{"11", "12"}, ProxyTypeSOCKS)
	if err != nil {
		t.Fatalf("SetType failed: %v", err)
	}
}

func TestSetType_EmptyIDs(t *testing.T) {
	c, _ := NewClient("test-key")
	err := c.SetType([]string{}, ProxyTypeHTTP)
	if err == nil {
		t.Fatal("expected error for empty IDs")
	}
}

// --- SetDescr tests ---

func TestSetDescr_Success(t *testing.T) {
	server := newMockServer(t, "setdescr", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  "48.80",
		"currency": "RUB",
		"count":    4,
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.SetDescr("newtest", nil, "test")
	if err != nil {
		t.Fatalf("SetDescr failed: %v", err)
	}
	if resp.Count != 4 {
		t.Errorf("expected count 4, got %d", resp.Count)
	}
}

func TestSetDescr_EmptyNewDescr(t *testing.T) {
	c, _ := NewClient("test-key")
	_, err := c.SetDescr("", nil, "")
	if err == nil {
		t.Fatal("expected error for empty newDescr")
	}
}

// --- Buy tests ---

func TestBuy_Success(t *testing.T) {
	server := newMockServer(t, "buy", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  42.5,
		"currency": "RUB",
		"order_id": 12345,
		"count":    1,
		"price":    6.3,
		"period":   7,
		"country":  "ru",
		"list": map[string]any{
			"15": map[string]any{
				"id":     "15",
				"ip":     "2a00::330",
				"host":   "185.22.134.250",
				"port":   "7330",
				"user":   "user1",
				"pass":   "pass1",
				"type":   "http",
				"active": "1",
			},
		},
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.Buy(BuyParams{
		Count:   1,
		Period:  7,
		Country: "ru",
		Version: IPv4,
	})
	if err != nil {
		t.Fatalf("Buy failed: %v", err)
	}
	if resp.OrderID != 12345 {
		t.Errorf("expected order_id 12345, got %d", resp.OrderID)
	}
	if resp.Price != 6.3 {
		t.Errorf("expected price 6.3, got %v", resp.Price)
	}
}

func TestBuy_InvalidParams(t *testing.T) {
	c, _ := NewClient("test-key")
	tests := []struct {
		name   string
		params BuyParams
	}{
		{"zero count", BuyParams{Count: 0, Period: 7, Country: "ru", Version: IPv4}},
		{"zero period", BuyParams{Count: 1, Period: 0, Country: "ru", Version: IPv4}},
		{"empty country", BuyParams{Count: 1, Period: 7, Country: "", Version: IPv4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := c.Buy(tt.params)
			if err == nil {
				t.Fatalf("expected error for %s", tt.name)
			}
		})
	}
}

// --- Prolong tests ---

func TestProlong_Success(t *testing.T) {
	server := newMockServer(t, "prolong", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  29,
		"currency": "RUB",
		"order_id": 12345,
		"price":    12.6,
		"period":   7,
		"count":    2,
		"list": map[string]any{
			"15": map[string]any{
				"id":       15,
				"date_end": "2016-07-15 06:30:27",
			},
		},
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.Prolong(7, []string{"15", "16"})
	if err != nil {
		t.Fatalf("Prolong failed: %v", err)
	}
	if resp.Count != 2 {
		t.Errorf("expected count 2, got %d", resp.Count)
	}
}

func TestProlong_EmptyIDs(t *testing.T) {
	c, _ := NewClient("test-key")
	_, err := c.Prolong(7, []string{})
	if err == nil {
		t.Fatal("expected error for empty IDs")
	}
}

// --- Delete tests ---

func TestDelete_Success(t *testing.T) {
	server := newMockServer(t, "delete", map[string]any{
		"status":   "yes",
		"user_id":  "1",
		"balance":  "48.80",
		"currency": "RUB",
		"count":    2,
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.Delete([]string{"15", "16"}, "")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if resp.Count != 2 {
		t.Errorf("expected count 2, got %d", resp.Count)
	}
}

func TestDelete_NoParams(t *testing.T) {
	c, _ := NewClient("test-key")
	_, err := c.Delete(nil, "")
	if err == nil {
		t.Fatal("expected error when both ids and descr are empty")
	}
}

// --- Check tests ---

func TestCheck_ByID(t *testing.T) {
	server := newMockServer(t, "check", map[string]any{
		"status":       "yes",
		"user_id":      "1",
		"balance":      "48.80",
		"currency":     "RUB",
		"proxy_id":     15,
		"proxy_status": true,
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.Check("15", "")
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if resp.ProxyID != 15 {
		t.Errorf("expected proxy_id 15, got %d", resp.ProxyID)
	}
	if !resp.ProxyStatus {
		t.Error("expected proxy_status true")
	}
}

func TestCheck_ByProxyStr(t *testing.T) {
	server := newMockServer(t, "check", map[string]any{
		"status":       "yes",
		"user_id":      "1",
		"balance":      "48.80",
		"currency":     "RUB",
		"proxy_id":     15,
		"proxy_status": false,
	})
	defer server.Close()

	c := newTestClient(t, server)
	resp, err := c.Check("", "192.168.1.1:8000:user:pass")
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if resp.ProxyStatus {
		t.Error("expected proxy_status false")
	}
}

func TestCheck_NoParams(t *testing.T) {
	c, _ := NewClient("test-key")
	_, err := c.Check("", "")
	if err == nil {
		t.Fatal("expected error when both id and proxyStr are empty")
	}
}

// --- Proxy option tests ---

func TestWithHTTPProxy_InvalidURL(t *testing.T) {
	_, err := NewClient("test-key", WithHTTPProxy("://invalid"))
	if err == nil {
		t.Fatal("expected error for invalid proxy URL")
	}
}

func TestWithHTTPProxy_Valid(t *testing.T) {
	c, err := NewClient("test-key", WithHTTPProxy("http://proxy.example.com:8080"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.httpClient.Transport == nil {
		t.Fatal("expected transport to be set")
	}
}

func TestWithSOCKS5Proxy(t *testing.T) {
	// This tests that the option does not error with valid params.
	// Actual SOCKS5 connectivity would require a real proxy.
	c, err := NewClient("test-key", WithSOCKS5Proxy("127.0.0.1:1080", "", ""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.httpClient.Transport == nil {
		t.Fatal("expected transport to be set")
	}
}

// --- ProxyVersion String tests ---

func TestProxyVersion_String(t *testing.T) {
	tests := []struct {
		version  ProxyVersion
		expected string
	}{
		{IPv4, "4"},
		{IPv4Shared, "3"},
		{IPv6, "6"},
		{ProxyVersion(99), "6"}, // default
	}
	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.version.String(); got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

// --- APIError formatting test ---

func TestAPIError_Error(t *testing.T) {
	err := &APIError{ErrorID: 100, Message: "Error key"}
	expected := "proxy6 API error 100: Error key"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

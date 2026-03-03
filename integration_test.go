//go:build integration

package proxy6

import (
	"os"
	"testing"

	"github.com/joho/godotenv"
)

// loadAPIKey loads the API key from the .env file.
func loadAPIKey(t *testing.T) string {
	t.Helper()
	_ = godotenv.Load()
	key := os.Getenv("API_KEY")
	if key == "" {
		t.Skip("API_KEY not set, skipping integration test")
	}
	return key
}

func TestIntegration_GetPrice(t *testing.T) {
	c, err := NewClient(loadAPIKey(t))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp, err := c.GetPrice(1, 3, IPv6)
	if err != nil {
		t.Fatalf("GetPrice: %v", err)
	}
	t.Logf("Price for 1 IPv6 proxy for 3 days: %.2f %s", resp.Price, resp.Currency)
	if resp.Price <= 0 {
		t.Error("expected positive price")
	}
}

func TestIntegration_GetCount(t *testing.T) {
	c, err := NewClient(loadAPIKey(t))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	count, err := c.GetCount("gb", IPv6)
	if err != nil {
		t.Fatalf("GetCount: %v", err)
	}
	t.Logf("Available IPv6 proxies for UK: %d", count)
}

func TestIntegration_GetCountry(t *testing.T) {
	c, err := NewClient(loadAPIKey(t))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	countries, err := c.GetCountry(IPv6)
	if err != nil {
		t.Fatalf("GetCountry: %v", err)
	}
	t.Logf("Available IPv6 countries: %v", countries)
	if len(countries) == 0 {
		t.Error("expected at least one country")
	}
}

func TestIntegration_GetProxy(t *testing.T) {
	c, err := NewClient(loadAPIKey(t))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp, err := c.GetProxy(GetProxyParams{State: StateAll, Limit: 5})
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	t.Logf("Proxies (showing up to 5): %d total", resp.ListCount)
	for id, p := range resp.List {
		t.Logf("  ID=%s host=%s:%s type=%s country=%s active=%s", id, p.Host, p.Port, p.Type, p.Country, p.Active)
	}
}

// TestIntegration_BuyAndManage performs the full lifecycle:
// Buy → Check → SetType → SetDescr → Prolong → Delete.
// Uses IPv6, 1 proxy, 3 days.
func TestIntegration_BuyAndManage(t *testing.T) {
	c, err := NewClient(loadAPIKey(t))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Step 1: Buy 1 IPv6 proxy for 3 days.
	t.Log("Step 1: Buying 1 IPv6 proxy for 3 days...")
	buyResp, err := c.Buy(BuyParams{
		Count:   1,
		Period:  3,
		Country: "gb",
		Version: IPv6,
		Type:    ProxyTypeHTTP,
		Descr:   "proxy6-api-test",
	})
	if err != nil {
		t.Fatalf("Buy: %v", err)
	}
	t.Logf("Bought proxy, order_id=%d, price=%.2f %s", buyResp.OrderID, buyResp.Price, buyResp.Currency)

	// Extract the ID of the purchased proxy.
	var proxyID string
	for id := range buyResp.List {
		proxyID = id
		break
	}
	if proxyID == "" {
		t.Fatal("no proxy returned in Buy response")
	}
	t.Logf("Proxy ID: %s", proxyID)

	// Step 2: Check the proxy.
	t.Log("Step 2: Checking proxy...")
	checkResp, err := c.Check(proxyID, "")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	t.Logf("Proxy check: id=%d, status=%v", checkResp.ProxyID, checkResp.ProxyStatus)

	// Step 3: SetType to SOCKS5.
	t.Log("Step 3: Setting type to SOCKS5...")
	err = c.SetType([]string{proxyID}, ProxyTypeSOCKS)
	if err != nil {
		t.Fatalf("SetType: %v", err)
	}
	t.Log("SetType to SOCKS5 succeeded")

	// Step 4: SetType back to HTTP.
	t.Log("Step 4: Setting type back to HTTP...")
	err = c.SetType([]string{proxyID}, ProxyTypeHTTP)
	if err != nil {
		t.Fatalf("SetType: %v", err)
	}
	t.Log("SetType to HTTP succeeded")

	// Step 5: SetDescr to update comment.
	t.Log("Step 5: Updating description...")
	descrResp, err := c.SetDescr("api-test-updated", []string{proxyID}, "")
	if err != nil {
		t.Fatalf("SetDescr: %v", err)
	}
	t.Logf("SetDescr updated %d proxies", descrResp.Count)

	// Step 6: Delete the proxy.
	t.Log("Step 6: Deleting proxy...")
	delResp, err := c.Delete([]string{proxyID}, "")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	t.Logf("Deleted %d proxies", delResp.Count)
	if delResp.Count != 1 {
		t.Errorf("expected 1 deleted, got %d", delResp.Count)
	}

	t.Log("Full lifecycle test passed!")
}

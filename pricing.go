package proxy6

import (
	"fmt"
	"net/url"
)

// GetPrice retrieves the cost of an order for the given parameters.
//
// Parameters:
//   - count: number of proxies
//   - period: rental period in days
//   - version: proxy IP version (IPv4, IPv4Shared, or IPv6)
//
// Returns pricing information including total cost and per-proxy cost.
func (c *Client) GetPrice(count, period int, version ProxyVersion) (*PriceResponse, error) {
	if count <= 0 {
		return nil, fmt.Errorf("proxy6: count must be positive, got %d", count)
	}
	if period <= 0 {
		return nil, fmt.Errorf("proxy6: period must be positive, got %d", period)
	}

	params := url.Values{}
	params.Set("count", fmt.Sprintf("%d", count))
	params.Set("period", fmt.Sprintf("%d", period))
	params.Set("version", version.String())

	var resp PriceResponse
	if err := c.do("getprice", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

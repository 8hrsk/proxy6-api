package proxy6

import (
	"fmt"
	"net/url"
	"strings"
)

// Buy purchases proxies with the given parameters.
//
// Parameters:
//   - params: BuyParams struct with Count, Period, Country, and Version required
//
// Returns details about the purchase including the list of purchased proxies.
func (c *Client) Buy(p BuyParams) (*BuyResponse, error) {
	if p.Count <= 0 {
		return nil, fmt.Errorf("proxy6: count must be positive, got %d", p.Count)
	}
	if p.Period <= 0 {
		return nil, fmt.Errorf("proxy6: period must be positive, got %d", p.Period)
	}
	if p.Country == "" {
		return nil, fmt.Errorf("proxy6: country must not be empty")
	}

	params := url.Values{}
	params.Set("count", fmt.Sprintf("%d", p.Count))
	params.Set("period", fmt.Sprintf("%d", p.Period))
	params.Set("country", p.Country)
	params.Set("version", p.Version.String())

	if p.Type != "" {
		params.Set("type", string(p.Type))
	}
	if p.Descr != "" {
		params.Set("descr", p.Descr)
	}
	if p.AutoProlong {
		params.Set("auto_prolong", "")
	}
	if p.NoKey {
		params.Set("nokey", "")
	}

	var resp BuyResponse
	if err := c.do("buy", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Prolong extends the rental period for the specified proxies.
//
// Parameters:
//   - period: extension period in days
//   - ids: list of internal proxy ID numbers to extend
//
// Returns details about the extension including new expiry dates.
func (c *Client) Prolong(period int, ids []string) (*ProlongResponse, error) {
	if period <= 0 {
		return nil, fmt.Errorf("proxy6: period must be positive, got %d", period)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("proxy6: ids must not be empty")
	}

	params := url.Values{}
	params.Set("period", fmt.Sprintf("%d", period))
	params.Set("ids", strings.Join(ids, ","))

	var resp ProlongResponse
	if err := c.do("prolong", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

package proxy6

import (
	"fmt"
	"net/url"
	"strings"
)

// GetProxy retrieves the list of your proxies with optional filtering.
//
// Parameters can be used to filter by state, description, and pagination.
// Pass an empty GetProxyParams{} to get all proxies with default settings.
func (c *Client) GetProxy(p GetProxyParams) (*ProxyListResponse, error) {
	params := url.Values{}

	if p.State != "" {
		params.Set("state", string(p.State))
	}
	if p.Descr != "" {
		params.Set("descr", p.Descr)
	}
	if p.NoKey {
		params.Set("nokey", "")
	}
	if p.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", p.Page))
	}
	if p.Limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", p.Limit))
	}

	var resp ProxyListResponse
	if err := c.do("getproxy", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetType changes the protocol type of the specified proxies.
//
// Parameters:
//   - ids: list of internal proxy ID numbers
//   - proxyType: the target type (ProxyTypeHTTP or ProxyTypeSOCKS)
func (c *Client) SetType(ids []string, proxyType ProxyType) error {
	if len(ids) == 0 {
		return fmt.Errorf("proxy6: ids must not be empty")
	}

	params := url.Values{}
	params.Set("ids", strings.Join(ids, ","))
	params.Set("type", string(proxyType))

	var resp baseResponse
	return c.do("settype", params, &resp)
}

// SetDescr updates the technical comment for proxies.
//
// Parameters:
//   - newDescr: the new comment (max 50 characters)
//   - ids: optional list of proxy IDs to update (if empty, oldDescr is used to match)
//   - oldDescr: optional old comment to match proxies by
//
// Returns the number of proxies whose description was changed.
func (c *Client) SetDescr(newDescr string, ids []string, oldDescr string) (*SetDescrResponse, error) {
	if newDescr == "" {
		return nil, fmt.Errorf("proxy6: newDescr must not be empty")
	}

	params := url.Values{}
	params.Set("new", newDescr)
	if len(ids) > 0 {
		params.Set("ids", strings.Join(ids, ","))
	}
	if oldDescr != "" {
		params.Set("old", oldDescr)
	}

	var resp SetDescrResponse
	if err := c.do("setdescr", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

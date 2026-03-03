package proxy6

import (
	"fmt"
	"net/url"
	"strings"
)

// Delete removes the specified proxies from your account.
//
// You must provide either ids or descr (or both).
//   - ids: list of internal proxy ID numbers
//   - descr: technical comment to match proxies for deletion
//
// Returns the number of deleted proxies.
func (c *Client) Delete(ids []string, descr string) (*DeleteResponse, error) {
	if len(ids) == 0 && descr == "" {
		return nil, fmt.Errorf("proxy6: either ids or descr must be provided")
	}

	params := url.Values{}
	if len(ids) > 0 {
		params.Set("ids", strings.Join(ids, ","))
	}
	if descr != "" {
		params.Set("descr", descr)
	}

	var resp DeleteResponse
	if err := c.do("delete", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Check validates whether a proxy is working.
//
// You must provide either id or proxyStr (not both).
//   - id: internal proxy ID number
//   - proxyStr: proxy string in format "ip:port:user:pass"
//
// Returns the check result with proxy status (true/false).
func (c *Client) Check(id string, proxyStr string) (*CheckResponse, error) {
	if id == "" && proxyStr == "" {
		return nil, fmt.Errorf("proxy6: either id or proxyStr must be provided")
	}

	params := url.Values{}
	if id != "" {
		params.Set("ids", id)
	}
	if proxyStr != "" {
		params.Set("proxy", proxyStr)
	}

	var resp CheckResponse
	if err := c.do("check", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

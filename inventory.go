package proxy6

import (
	"net/url"
)

// GetCount retrieves the available number of proxies for a specific country.
//
// Parameters:
//   - country: country code in iso2 format (e.g., "ru", "us")
//   - version: proxy IP version (IPv4, IPv4Shared, or IPv6)
//
// Returns the number of available proxies.
func (c *Client) GetCount(country string, version ProxyVersion) (int, error) {
	params := url.Values{}
	if country != "" {
		params.Set("country", country)
	}
	params.Set("version", version.String())

	var resp CountResponse
	if err := c.do("getcount", params, &resp); err != nil {
		return 0, err
	}
	return int(resp.Count), nil
}

// GetCountry retrieves the list of available countries for the given proxy version.
//
// Parameters:
//   - version: proxy IP version (IPv4, IPv4Shared, or IPv6)
//
// Returns a slice of country codes in iso2 format.
func (c *Client) GetCountry(version ProxyVersion) ([]string, error) {
	params := url.Values{}
	params.Set("version", version.String())

	var resp CountryResponse
	if err := c.do("getcountry", params, &resp); err != nil {
		return nil, err
	}
	return resp.List, nil
}

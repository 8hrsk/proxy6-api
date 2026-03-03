// Package proxy6 provides a Go client for the proxy6.net API.
//
// It supports all available API methods and allows API calls through
// HTTP, HTTPS, or SOCKS5 proxies for use in regions where the service
// may be blocked.
package proxy6

import (
	"encoding/json"
	"strconv"
)

// Int is an integer that unmarshals from a JSON integer or string.
type Int int

func (i *Int) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		val, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		*i = Int(val)
		return nil
	}
	var val int
	if err := json.Unmarshal(b, &val); err != nil {
		return err
	}
	*i = Int(val)
	return nil
}

// Float64 is a float64 that unmarshals from a JSON number or string.
type Float64 float64

func (f *Float64) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		val, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		*f = Float64(val)
		return nil
	}
	var val float64
	if err := json.Unmarshal(b, &val); err != nil {
		return err
	}
	*f = Float64(val)
	return nil
}

// ProxyVersion represents the IP version of proxies.
type ProxyVersion int

const (
	// IPv4 represents IPv4 proxies.
	IPv4 ProxyVersion = 4
	// IPv4Shared represents IPv4 Shared proxies.
	IPv4Shared ProxyVersion = 3
	// IPv6 represents IPv6 proxies.
	IPv6 ProxyVersion = 6
)

// String returns the string representation of ProxyVersion.
func (v ProxyVersion) String() string {
	switch v {
	case IPv4:
		return "4"
	case IPv4Shared:
		return "3"
	case IPv6:
		return "6"
	default:
		return "6"
	}
}

// ProxyType represents the protocol type of proxies.
type ProxyType string

const (
	// ProxyTypeHTTP represents HTTPS proxy type.
	ProxyTypeHTTP ProxyType = "http"
	// ProxyTypeSOCKS represents SOCKS5 proxy type.
	ProxyTypeSOCKS ProxyType = "socks"
)

// ProxyState represents the state filter for listing proxies.
type ProxyState string

const (
	// StateActive filters for active proxies.
	StateActive ProxyState = "active"
	// StateExpired filters for expired proxies.
	StateExpired ProxyState = "expired"
	// StateExpiring filters for expiring proxies.
	StateExpiring ProxyState = "expiring"
	// StateAll returns all proxies (default).
	StateAll ProxyState = "all"
)

// baseResponse is used internally to detect API errors.
// Only status/error fields are included because other fields like
// "balance" have inconsistent types across endpoints.
type baseResponse struct {
	Status  string `json:"status"`
	ErrorID int    `json:"error_id,omitempty"`
	Error   string `json:"error,omitempty"`
}

// PriceResponse is the response from the GetPrice method.
type PriceResponse struct {
	UserID      string  `json:"user_id"`
	Balance     Float64 `json:"balance"`
	Currency    string  `json:"currency"`
	Price       Float64 `json:"price"`
	PriceSingle Float64 `json:"price_single"`
	Period      Int     `json:"period"`
	Count       Int     `json:"count"`
}

// CountResponse is the response from the GetCount method.
type CountResponse struct {
	UserID   string  `json:"user_id"`
	Balance  Float64 `json:"balance"`
	Currency string  `json:"currency"`
	Count    Int     `json:"count"`
}

// CountryResponse is the response from the GetCountry method.
type CountryResponse struct {
	UserID   string   `json:"user_id"`
	Balance  Float64  `json:"balance"`
	Currency string   `json:"currency"`
	List     []string `json:"list"`
}

// ProxyItem represents a single proxy entry returned by the API.
type ProxyItem struct {
	ID          string `json:"id"`
	IP          string `json:"ip"`
	Host        string `json:"host"`
	Port        string `json:"port"`
	User        string `json:"user"`
	Pass        string `json:"pass"`
	Type        string `json:"type"`
	Country     string `json:"country"`
	Date        string `json:"date"`
	DateEnd     string `json:"date_end"`
	UnixTime    int64  `json:"unixtime"`
	UnixTimeEnd int64  `json:"unixtime_end"`
	Descr       string `json:"descr"`
	Active      string `json:"active"`
}

// ProxyListResponse is the response from the GetProxy method.
type ProxyListResponse struct {
	UserID    string               `json:"user_id"`
	Balance   Float64              `json:"balance"`
	Currency  string               `json:"currency"`
	ListCount Int                  `json:"list_count"`
	List      map[string]ProxyItem `json:"list"`
	Page      Int                  `json:"page"`
}

// GetProxyParams contains parameters for the GetProxy method.
type GetProxyParams struct {
	// State filters proxies by state. Default: StateAll.
	State ProxyState
	// Descr filters proxies by technical comment.
	Descr string
	// NoKey if true, the list will be returned without keys.
	NoKey bool
	// Page is the page number. Default: 1.
	Page int
	// Limit is the number of proxies per page. Default/max: 1000.
	Limit int
}

// BuyParams contains parameters for the Buy method.
type BuyParams struct {
	// Count is the number of proxies to purchase (required).
	Count int
	// Period is the rental period in days (required).
	Period int
	// Country is the country code in iso2 format (required).
	Country string
	// Version is the proxy IP version (required).
	Version ProxyVersion
	// Type is the proxy protocol. Default: ProxyTypeHTTP.
	Type ProxyType
	// Descr is an optional technical comment (max 50 chars).
	Descr string
	// AutoProlong enables auto-renewal for purchased proxies.
	AutoProlong bool
	// NoKey if true, the list will be returned without keys.
	NoKey bool
}

// BuyResponse is the response from the Buy method.
type BuyResponse struct {
	UserID      string               `json:"user_id"`
	Balance     Float64              `json:"balance"`
	Currency    string               `json:"currency"`
	OrderID     Int                  `json:"order_id"`
	Count       Int                  `json:"count"`
	Price       Float64              `json:"price"`
	PriceSingle Float64              `json:"price_single"`
	Period      Int                  `json:"period"`
	Country     string               `json:"country"`
	List        map[string]ProxyItem `json:"list"`
}

// ProlongItem represents a proxy after extension.
type ProlongItem struct {
	ID          Int    `json:"id"`
	DateEnd     string `json:"date_end"`
	UnixTimeEnd int64  `json:"unixtime_end"`
}

// ProlongResponse is the response from the Prolong method.
type ProlongResponse struct {
	UserID      string                 `json:"user_id"`
	Balance     Float64                `json:"balance"`
	Currency    string                 `json:"currency"`
	OrderID     Int                    `json:"order_id"`
	Price       Float64                `json:"price"`
	PriceSingle Float64                `json:"price_single"`
	Period      Int                    `json:"period"`
	Count       Int                    `json:"count"`
	List        map[string]ProlongItem `json:"list"`
}

// DeleteResponse is the response from the Delete method.
type DeleteResponse struct {
	UserID   string  `json:"user_id"`
	Balance  Float64 `json:"balance"`
	Currency string  `json:"currency"`
	Count    Int     `json:"count"`
}

// SetDescrResponse is the response from the SetDescr method.
type SetDescrResponse struct {
	UserID   string  `json:"user_id"`
	Balance  Float64 `json:"balance"`
	Currency string  `json:"currency"`
	Count    Int     `json:"count"`
}

// CheckResponse is the response from the Check method.
type CheckResponse struct {
	UserID      string  `json:"user_id"`
	Balance     Float64 `json:"balance"`
	Currency    string  `json:"currency"`
	ProxyID     Int     `json:"proxy_id"`
	ProxyStatus bool    `json:"proxy_status"`
}

# proxy6-api

A Go client library for the [proxy6.net](https://proxy6.net/) API. Supports all API methods and allows API calls through HTTP, HTTPS, or SOCKS5 proxies for use in regions where the service may be blocked.

## Installation

```bash
go get github.com/8hrsk/proxy6-api
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "os"

    proxy6 "github.com/8hrsk/proxy6-api"
)

func main() {
    client, err := proxy6.NewClient(os.Getenv("API_KEY"))
    if err != nil {
        log.Fatal(err)
    }

    countries, err := client.GetCountry(proxy6.IPv4)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Countries:", countries)
}
```

## ⚠️ Security: Storing Your API Key

**You SHOULD and MUST store your API key in a `.env` file or environment variable.** Never hardcode secrets in source code or commit them to version control.

Create a `.env` file:
```
API_KEY=your-api-key-here
```

Add `.env` to your `.gitignore`:
```
.env
```

Load it in your application using [godotenv](https://github.com/joho/godotenv) or your OS environment.

## Using a Proxy

If proxy6.net is blocked in your region, you can route API calls through a proxy:

```go
// HTTP/HTTPS proxy
client, err := proxy6.NewClient(apiKey, proxy6.WithHTTPProxy("http://proxy:8080"))

// SOCKS5 proxy
client, err := proxy6.NewClient(apiKey, proxy6.WithSOCKS5Proxy("127.0.0.1:1080", "user", "pass"))

// SOCKS5 without auth
client, err := proxy6.NewClient(apiKey, proxy6.WithSOCKS5Proxy("127.0.0.1:1080", "", ""))
```

## API Methods

| Method | Description |
|---|---|
| `GetPrice(count, period, version)` | Get order cost |
| `GetCount(country, version)` | Get available proxy count |
| `GetCountry(version)` | Get available countries |
| `GetProxy(params)` | List your proxies |
| `SetType(ids, type)` | Change proxy protocol |
| `SetDescr(new, ids, old)` | Update proxy description |
| `Buy(params)` | Purchase proxies |
| `Prolong(period, ids)` | Extend proxy rental |
| `Delete(ids, descr)` | Delete proxies |
| `Check(id, proxyStr)` | Check proxy validity |

### Constants

```go
// Proxy versions
proxy6.IPv4       // IPv4
proxy6.IPv4Shared // IPv4 Shared
proxy6.IPv6       // IPv6

// Proxy types
proxy6.ProxyTypeHTTP  // HTTPS
proxy6.ProxyTypeSOCKS // SOCKS5

// Proxy states (for GetProxy filter)
proxy6.StateActive
proxy6.StateExpired
proxy6.StateExpiring
proxy6.StateAll
```

### Example: Buy & Manage Proxies

```go
// Buy 1 IPv4 proxy in Russia for 3 days
resp, err := client.Buy(proxy6.BuyParams{
    Count:   1,
    Period:  3,
    Country: "ru",
    Version: proxy6.IPv4,
    Type:    proxy6.ProxyTypeHTTP,
    Descr:   "my-project",
})

// Check proxy status
check, err := client.Check("15", "")

// Change to SOCKS5
err = client.SetType([]string{"15"}, proxy6.ProxyTypeSOCKS)

// Extend by 7 days
prolong, err := client.Prolong(7, []string{"15"})

// Delete
del, err := client.Delete([]string{"15"}, "")
```

### Error Handling

API errors are returned as `*proxy6.APIError`:

```go
resp, err := client.GetPrice(1, 30, proxy6.IPv4)
if err != nil {
    var apiErr *proxy6.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API error %d: %s\n", apiErr.ErrorID, apiErr.Message)
    }
}
```

## Running Tests

```bash
# Unit tests (mocked, no API key needed)
go test -v ./...

# Integration tests (needs API_KEY in .env)
go test -tags=integration -v ./...
```

## License

See [LICENSE](LICENSE) file.

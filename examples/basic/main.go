package main

import (
	"fmt"
	"log"
	"os"

	proxy6 "github.com/8hrsk/proxy6-api"
)

func main() {
	// Load your API key from an environment variable.
	// Store it in a .env file or your OS environment.
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("API_KEY environment variable is required")
	}

	// Create a client (optionally with proxy support).
	client, err := proxy6.NewClient(apiKey)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Example with proxy:
	// client, err := proxy6.NewClient(apiKey, proxy6.WithHTTPProxy("http://proxy:8080"))
	// client, err := proxy6.NewClient(apiKey, proxy6.WithSOCKS5Proxy("127.0.0.1:1080", "user", "pass"))

	// Get available countries for IPv4.
	countries, err := client.GetCountry(proxy6.IPv4)
	if err != nil {
		log.Fatalf("GetCountry failed: %v", err)
	}
	fmt.Printf("Available IPv4 countries: %v\n", countries)

	// Get the price for 1 proxy for 30 days.
	price, err := client.GetPrice(1, 30, proxy6.IPv4)
	if err != nil {
		log.Fatalf("GetPrice failed: %v", err)
	}
	fmt.Printf("Price: %.2f %s (%.2f per proxy)\n", price.Price, price.Currency, price.PriceSingle)

	// List your current proxies.
	proxies, err := client.GetProxy(proxy6.GetProxyParams{
		State: proxy6.StateActive,
		Limit: 10,
	})
	if err != nil {
		log.Fatalf("GetProxy failed: %v", err)
	}
	fmt.Printf("You have %d active proxies\n", proxies.ListCount)
	for id, p := range proxies.List {
		fmt.Printf("  [%s] %s:%s (%s, %s)\n", id, p.Host, p.Port, p.Type, p.Country)
	}
}

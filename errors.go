package proxy6

import "fmt"

// APIError represents an error returned by the proxy6.net API.
type APIError struct {
	// ErrorID is the numeric error code from the API.
	ErrorID int `json:"error_id"`
	// Message is the human-readable error description.
	Message string `json:"error"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("proxy6 API error %d: %s", e.ErrorID, e.Message)
}

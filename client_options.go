package incidentio

import (
	"net/http"
	"time"
)

// Option is a function that configures a Client.
type Option func(*Client)

// WithHTTPClient sets the *http.Client to use for requests.
// If not provided, http.DefaultClient will be used.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithBaseURL allows overriding the default API base URL.
// This is useful for testing or for enterprise customers with a custom domain.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithTimeout sets a timeout for all requests made by the client.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if c.httpClient == nil {
			c.httpClient = &http.Client{}
		}
		c.httpClient.Timeout = timeout
	}
}

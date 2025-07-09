package incidentio

import (
	"fmt"
	"io"
	"net/http"
)

// APIError represents an error returned by the incident.io API.
type APIError struct {
	// StatusCode is the HTTP status code of the response.
	StatusCode int

	// Body is the raw response body.
	Body []byte

	// message is the error message.
	message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("incident.io API error: status_code=%d, message=%s", e.StatusCode, e.message)
}

// newAPIError creates a new APIError from an HTTP response.
func newAPIError(resp *http.Response) *APIError {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			message:    "failed to read response body",
		}
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Body:       body,
		message:    string(body), // Often the body itself is a useful message
	}
}

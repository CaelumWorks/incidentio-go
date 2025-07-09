package incidentio

import (
	"context"
	"fmt"
)

// AlertSourceService handles communication with the alert source related
// methods of the incident.io API.
type AlertSourceService struct {
	client *Client
}

// List lists all alert sources.
func (s *AlertSourceService) List(ctx context.Context) (*ListAlertSourcesResponse, error) {
	req, err := s.client.newRequest(ctx, "GET", "alert_sources", nil)
	if err != nil {
		return nil, err
	}

	var listResponse ListAlertSourcesResponse
	_, err = s.client.do(req, &listResponse)
	if err != nil {
		return nil, err
	}

	return &listResponse, nil
}

// Get retrieves a single alert source by its ID.
func (s *AlertSourceService) Get(ctx context.Context, id string) (*GetAlertSourceResponse, error) {
	path := fmt.Sprintf("alert_sources/%s", id)
	req, err := s.client.newRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	var getResponse GetAlertSourceResponse
	// Note: The API might return the object directly, not nested under "alert_source".
	// If so, you would decode directly into an AlertSource struct.
	// We assume the nested structure for consistency.
	_, err = s.client.do(req, &getResponse)
	if err != nil {
		return nil, err
	}

	return &getResponse, nil
}

// Create creates a new alert source.
func (s *AlertSourceService) Create(ctx context.Context, createReq CreateAlertSourceRequest) (*CreateAlertSourceResponse, error) {
	req, err := s.client.newRequest(ctx, "POST", "alert_sources", createReq)
	if err != nil {
		return nil, err
	}

	var createResponse CreateAlertSourceResponse
	_, err = s.client.do(req, &createResponse)
	if err != nil {
		return nil, err
	}

	return &createResponse, nil
}

// Update modifies an existing alert source.
func (s *AlertSourceService) Update(ctx context.Context, id string, updateReq UpdateAlertSourceRequest) (*UpdateAlertSourceResponse, error) {
	path := fmt.Sprintf("alert_sources/%s", id)
	req, err := s.client.newRequest(ctx, "PUT", path, updateReq)
	if err != nil {
		return nil, err
	}

	var updateResponse UpdateAlertSourceResponse
	_, err = s.client.do(req, &updateResponse)
	if err != nil {
		return nil, err
	}

	return &updateResponse, nil
}

// Delete deletes an alert source by its ID. It returns an error if the
// operation fails. A nil error indicates success.
func (s *AlertSourceService) Delete(ctx context.Context, id string) error {
	path := fmt.Sprintf("alert_sources/%s", id)
	req, err := s.client.newRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}

	_, err = s.client.do(req, nil)
	return err
}

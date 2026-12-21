package paddle

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/pkg/errors"
)

// WebhookHistoryRequest pages through past alerts; zero values are not sent.
type WebhookHistoryRequest struct {
	Page          int
	AlertsPerPage int
	// QueryTail starts the period and QueryHead ends it; Paddle keeps the last 90 days.
	QueryTail time.Time
	QueryHead time.Time
}

// WebhookHistoryResponse is one page of past alerts.
type WebhookHistoryResponse struct {
	CurrentPage   int
	TotalPages    int
	AlertsPerPage int
	TotalAlerts   int
	Alerts        []WebhookHistoryAlert
}

// WebhookHistoryAlert is a sent alert.
type WebhookHistoryAlert struct {
	ID        int64
	AlertID   int64
	AlertName Alert
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	Attempts  int
	// Fields is the alert payload without alert_id and alert_name; numbers are JSON numbers here, not strings.
	Fields json.RawMessage
}

type webhookHistoryRequest struct {
	Page          int        `schema:"page,omitempty"`
	AlertsPerPage int        `schema:"alerts_per_page,omitempty"`
	QueryTail     customTime `schema:"query_tail,omitempty"`
	QueryHead     customTime `schema:"query_head,omitempty"`
}

type webhookHistoryAlertResponse struct {
	ID        int64           `json:"id"`
	AlertID   int64           `json:"alert_id"`
	AlertName Alert           `json:"alert_name"`
	Status    string          `json:"status"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
	Attempts  int             `json:"attempts"`
	Fields    json.RawMessage `json:"fields"`
}

type webhookHistoryResponse struct {
	baseAPIResponse
	Response struct {
		CurrentPage   int                           `json:"current_page"`
		TotalPages    int                           `json:"total_pages"`
		AlertsPerPage int                           `json:"alerts_per_page"`
		TotalAlerts   int                           `json:"total_alerts"`
		Data          []webhookHistoryAlertResponse `json:"data"`
	} `json:"response"`
}

// WebhookHistory returns a page of the alerts sent in the last 90 days.
// For more - https://classic.paddle.com/api-reference/reference/alert-api/ (Get Webhook History)
func (c *Client) WebhookHistory(ctx context.Context, request WebhookHistoryRequest) (*WebhookHistoryResponse, error) {
	body := webhookHistoryRequest{
		Page:          request.Page,
		AlertsPerPage: request.AlertsPerPage,
		QueryTail:     toCustomTime(request.QueryTail),
		QueryHead:     toCustomTime(request.QueryHead),
	}
	req, err := c.NewRequest(ctx, http.MethodPost, "2.0/alert/webhooks", body, false, true)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("got status code: %d", resp.StatusCode)
	}
	var data webhookHistoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, errors.WithStack(err)
	}
	if !data.IsSuccess() {
		return nil, &data
	}
	history := &WebhookHistoryResponse{
		CurrentPage:   data.Response.CurrentPage,
		TotalPages:    data.Response.TotalPages,
		AlertsPerPage: data.Response.AlertsPerPage,
		TotalAlerts:   data.Response.TotalAlerts,
		Alerts:        make([]WebhookHistoryAlert, 0, len(data.Response.Data)),
	}
	for _, a := range data.Response.Data {
		createdAt, err := parseTime(a.CreatedAt)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		updatedAt, err := parseTime(a.UpdatedAt)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		history.Alerts = append(history.Alerts, WebhookHistoryAlert{
			ID:        a.ID,
			AlertID:   a.AlertID,
			AlertName: a.AlertName,
			Status:    a.Status,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
			Attempts:  a.Attempts,
			Fields:    a.Fields,
		})
	}
	return history, nil
}

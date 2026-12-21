package paddle

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookHistory(t *testing.T) {
	for _, tc := range []struct {
		name         string
		request      WebhookHistoryRequest
		responseCode int
		responseFile string
		responseBody string
		want         *WebhookHistoryResponse
		wantFields   string
		wantErr      string
		wantForm     url.Values
	}{
		{
			name: "success",
			request: WebhookHistoryRequest{
				Page:          1,
				AlertsPerPage: 5,
				QueryTail:     time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC),
				QueryHead:     time.Date(2026, 11, 2, 6, 0, 0, 0, time.UTC),
			},
			responseCode: http.StatusOK,
			responseFile: "testdata/webhook-history-1.json",
			want: &WebhookHistoryResponse{
				CurrentPage:   1,
				TotalPages:    4,
				AlertsPerPage: 5,
				TotalAlerts:   16,
				Alerts: []WebhookHistoryAlert{
					{
						ID:        1,
						AlertID:   2,
						AlertName: AlertSubscriptionPaymentRefunded,
						Status:    "Success",
						CreatedAt: time.Date(2026, 11, 2, 5, 14, 18, 0, time.UTC),
						UpdatedAt: time.Date(2026, 11, 2, 5, 15, 20, 0, time.UTC),
						Attempts:  1,
					},
				},
			},
			wantFields: `{"amount": 5.24, "refund_type": "full", "passthrough": "{\"order_id\":\"o1\"}"}`,
			wantForm: url.Values{
				"vendor_id":        {"123"},
				"vendor_auth_code": {"12ac"},
				"page":             {"1"},
				"alerts_per_page":  {"5"},
				"query_tail":       {"2026-11-02 00:00:00"},
				"query_head":       {"2026-11-02 06:00:00"},
			},
		},
		{
			name:         "no filters",
			responseCode: http.StatusOK,
			responseBody: `{"success": true, "response": {"current_page": 1, "total_pages": 1, "data": []}}`,
			want: &WebhookHistoryResponse{
				CurrentPage: 1,
				TotalPages:  1,
				Alerts:      []WebhookHistoryAlert{},
			},
			wantForm: url.Values{
				"vendor_id":        {"123"},
				"vendor_auth_code": {"12ac"},
			},
		},
		{
			name:         "api error",
			responseCode: http.StatusOK,
			responseBody: `{"success": false, "error": {"code": 107, "message": "You don't have permission to access this resource"}}`,
			wantErr:      "paddle error - 107:You don't have permission to access this resource",
		},
		{
			name:         "bad status",
			responseCode: http.StatusInternalServerError,
			responseBody: `{"success": true, "response": {"data": []}}`,
			wantErr:      "got status code: 500",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(tc.responseBody)
			if tc.responseFile != "" {
				var err error
				body, err = os.ReadFile(tc.responseFile)
				require.NoError(t, err)
			}
			WithTestServer(t, tc.responseCode, body, func(url string, rCh <-chan *http.Request) {
				c, err := NewClient(Settings{URL: url, VendorID: "123", VendorAuthCode: "12ac"})
				require.NoError(t, err)

				history, err := c.WebhookHistory(context.Background(), tc.request)

				r := <-rCh
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/2.0/alert/webhooks", r.URL.Path)
				if tc.wantErr != "" {
					require.EqualError(t, err, tc.wantErr)
					return
				}
				require.NoError(t, err)
				var fields []json.RawMessage
				for i := range history.Alerts {
					fields = append(fields, history.Alerts[i].Fields)
					history.Alerts[i].Fields = nil
				}
				assert.Equal(t, tc.want, history)
				if tc.wantFields != "" {
					require.Len(t, fields, 1)
					assert.JSONEq(t, tc.wantFields, string(fields[0]))
				}
				require.NoError(t, r.ParseForm())
				assert.Equal(t, tc.wantForm, r.PostForm)
			})
		})
	}
}

package paddle

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPayments(t *testing.T) {
	paid := true
	for _, tc := range []struct {
		name         string
		request      ListPaymentsRequest
		responseCode int
		responseFile string
		responseBody string
		want         []Payment
		wantErr      string
		wantForm     url.Values
	}{
		{
			name: "success",
			request: ListPaymentsRequest{
				SubscriptionID: 38250401,
				IsPaid:         &paid,
				From:           time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC),
				To:             time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			},
			responseCode: http.StatusOK,
			responseFile: "testdata/list-payments-1.json",
			want: []Payment{
				{
					ID:             171790968,
					SubscriptionID: 38250401,
					Amount:         "178.8",
					Currency:       "TRY",
					PayoutDate:     time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC),
					IsPaid:         true,
					IsOneOffCharge: false,
					ReceiptURL:     "https://example.com/r/1",
				},
				{
					ID:             171790969,
					SubscriptionID: 38250401,
					Amount:         "4.99",
					Currency:       "USD",
					PayoutDate:     time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
					IsPaid:         false,
					IsOneOffCharge: true,
				},
			},
			wantForm: url.Values{
				"vendor_id":        {"123"},
				"vendor_auth_code": {"12ac"},
				"subscription_id":  {"38250401"},
				"is_paid":          {"1"},
				"from":             {"2026-10-31"},
				"to":               {"2026-12-01"},
			},
		},
		{
			name:         "no filters",
			responseCode: http.StatusOK,
			responseBody: `{"success": true, "response": []}`,
			want:         []Payment{},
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
			responseBody: `{"success": true, "response": []}`,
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

				payments, err := c.ListPayments(context.Background(), tc.request)

				r := <-rCh
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/2.0/subscription/payments", r.URL.Path)
				if tc.wantErr != "" {
					require.EqualError(t, err, tc.wantErr)
					return
				}
				require.NoError(t, err)
				assert.Equal(t, tc.want, payments)
				require.NoError(t, r.ParseForm())
				assert.Equal(t, tc.wantForm, r.PostForm)
			})
		})
	}
}

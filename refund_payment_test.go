package paddle

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRefundPayment(t *testing.T) {
	for _, tc := range []struct {
		name          string
		request       RefundPaymentRequest
		responseCode  int
		responseFile  string
		responseBody  string
		want          int64
		wantErr       string
		wantNoRequest bool
		wantForm      url.Values
	}{
		{
			name:         "full refund",
			request:      RefundPaymentRequest{OrderID: "12345678-90"},
			responseCode: http.StatusOK,
			responseFile: "testdata/refund-payment-1.json",
			want:         12345,
			wantForm: url.Values{
				"vendor_id":        {"123"},
				"vendor_auth_code": {"12ac"},
				"order_id":         {"12345678-90"},
			},
		},
		{
			name:         "partial refund with reason",
			request:      RefundPaymentRequest{OrderID: "12345678-90", Amount: "1.50", Reason: "duplicate"},
			responseCode: http.StatusOK,
			responseFile: "testdata/refund-payment-1.json",
			want:         12345,
			wantForm: url.Values{
				"vendor_id":        {"123"},
				"vendor_auth_code": {"12ac"},
				"order_id":         {"12345678-90"},
				"amount":           {"1.50"},
				"reason":           {"duplicate"},
			},
		},
		{
			name:          "empty order id",
			request:       RefundPaymentRequest{Amount: "1.50"},
			responseCode:  http.StatusOK,
			responseFile:  "testdata/refund-payment-1.json",
			wantErr:       "paddle: order_id is required",
			wantNoRequest: true,
		},
		{
			name:         "api error",
			request:      RefundPaymentRequest{OrderID: "12345678-90"},
			responseCode: http.StatusOK,
			responseBody: `{"success": false, "error": {"code": 172, "message": "The payment has already been refunded"}}`,
			wantErr:      "paddle error - 172:The payment has already been refunded",
		},
		{
			name:         "bad status",
			request:      RefundPaymentRequest{OrderID: "12345678-90"},
			responseCode: http.StatusInternalServerError,
			responseFile: "testdata/refund-payment-1.json",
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

				refundRequestID, err := c.RefundPayment(context.Background(), tc.request)

				if tc.wantNoRequest {
					assert.Len(t, rCh, 0)
					require.EqualError(t, err, tc.wantErr)
					return
				}
				r := <-rCh
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/2.0/payment/refund", r.URL.Path)
				if tc.wantErr != "" {
					require.EqualError(t, err, tc.wantErr)
					return
				}
				require.NoError(t, err)
				assert.Equal(t, tc.want, refundRequestID)
				require.NoError(t, r.ParseForm())
				assert.Equal(t, tc.wantForm, r.PostForm)
			})
		})
	}
}

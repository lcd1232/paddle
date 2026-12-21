package paddle

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/pkg/errors"
)

// RefundPaymentRequest asks Paddle to refund an order.
type RefundPaymentRequest struct {
	// OrderID is required; subscription orders are hyphenated, one-time orders are numbers.
	OrderID string
	// Amount is a partial refund in the order currency, such as "1.50"; empty refunds the whole payment.
	Amount string
	// Reason is shown in the seller dashboard, up to 255 characters.
	Reason string
}

type refundPaymentRequest struct {
	OrderID string `schema:"order_id"`
	Amount  string `schema:"amount,omitempty"`
	Reason  string `schema:"reason,omitempty"`
}

type refundPaymentResponse struct {
	baseAPIResponse
	Response struct {
		RefundRequestID int64 `json:"refund_request_id"`
	} `json:"response"`
}

// RefundPayment requests a refund, which Paddle reviews before the refund webhook arrives.
// The success body is not in Paddle's current docs: it is taken as {"response":{"refund_request_id":…}}.
// For more - https://developer.paddle.com/api-reference/a46e727d18db9-refund-payment
func (c *Client) RefundPayment(ctx context.Context, request RefundPaymentRequest) (refundRequestID int64, err error) {
	if request.OrderID == "" {
		return 0, errors.New("paddle: order_id is required")
	}
	req, err := c.NewRequest(ctx, http.MethodPost, "2.0/payment/refund", refundPaymentRequest(request), false, true)
	if err != nil {
		return 0, errors.WithStack(err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return 0, errors.Errorf("got status code: %d", resp.StatusCode)
	}
	var data refundPaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, errors.WithStack(err)
	}
	if !data.IsSuccess() {
		return 0, &data
	}
	return data.Response.RefundRequestID, nil
}

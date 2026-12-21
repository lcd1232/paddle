package paddle

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/pkg/errors"
)

// ListPaymentsRequest filters payments; zero values are not sent.
type ListPaymentsRequest struct {
	SubscriptionID int64
	Plan           int64
	IsPaid         *bool
	// From and To are dates, and Paddle excludes both of them from the result.
	From           time.Time
	To             time.Time
	IsOneOffCharge *bool
}

// Payment is a paid or upcoming subscription payment.
type Payment struct {
	ID             int64
	SubscriptionID int64
	// Amount is what the customer was charged, tax included.
	Amount   json.Number
	Currency string
	// PayoutDate is the UTC date of the payment, at midnight.
	PayoutDate     time.Time
	IsPaid         bool
	IsOneOffCharge bool
	ReceiptURL     string
}

type listPaymentsRequest struct {
	SubscriptionID int64       `schema:"subscription_id,omitempty"`
	Plan           int64       `schema:"plan,omitempty"`
	IsPaid         *customBool `schema:"is_paid,omitempty"`
	From           customDate  `schema:"from,omitempty"`
	To             customDate  `schema:"to,omitempty"`
	IsOneOffCharge *customBool `schema:"is_one_off_charge,omitempty"`
}

type paymentResponse struct {
	ID             int64       `json:"id"`
	SubscriptionID int64       `json:"subscription_id"`
	Amount         json.Number `json:"amount"`
	Currency       string      `json:"currency"`
	PayoutDate     string      `json:"payout_date"`
	IsPaid         customBool  `json:"is_paid"`
	IsOneOffCharge customBool  `json:"is_one_off_charge"`
	ReceiptURL     string      `json:"receipt_url"`
}

type listPaymentsResponse struct {
	baseAPIResponse
	Response []paymentResponse `json:"response"`
}

// ListPayments lists subscription payments. Paddle returns at most 500 of them, so narrow From and To.
// For more - https://classic.paddle.com/api-reference/reference/subscription-api/ (List Payments)
func (c *Client) ListPayments(ctx context.Context, request ListPaymentsRequest) ([]Payment, error) {
	body := listPaymentsRequest{
		SubscriptionID: request.SubscriptionID,
		Plan:           request.Plan,
		IsPaid:         toCustomBoolPointer(request.IsPaid),
		From:           toCustomDate(request.From),
		To:             toCustomDate(request.To),
		IsOneOffCharge: toCustomBoolPointer(request.IsOneOffCharge),
	}
	req, err := c.NewRequest(ctx, http.MethodPost, "2.0/subscription/payments", body, false, true)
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
	var data listPaymentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, errors.WithStack(err)
	}
	if !data.IsSuccess() {
		return nil, &data
	}
	payments := make([]Payment, 0, len(data.Response))
	for _, p := range data.Response {
		payoutDate, err := parseDate(p.PayoutDate)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		payments = append(payments, Payment{
			ID:             p.ID,
			SubscriptionID: p.SubscriptionID,
			Amount:         p.Amount,
			Currency:       p.Currency,
			PayoutDate:     payoutDate,
			IsPaid:         bool(p.IsPaid),
			IsOneOffCharge: bool(p.IsOneOffCharge),
			ReceiptURL:     p.ReceiptURL,
		})
	}
	return payments, nil
}

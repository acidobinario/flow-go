package flow

import (
	"context"
	"encoding/json"
)

// RefundService covers Flow's refund endpoints.
type RefundService struct{ c *Client }

// RefundStatus is the state of a refund.
type RefundStatus string

// Refund states.
const (
	RefundCreated  RefundStatus = "created"
	RefundAccepted RefundStatus = "accepted"
	RefundRejected RefundStatus = "rejected"
	RefundRefunded RefundStatus = "refunded"
	RefundCanceled RefundStatus = "canceled"
)

// CreateRefundRequest holds the parameters of refund/create. Identify the
// payment being refunded with CommerceTrxID or FlowTrxID.
type CreateRefundRequest struct {
	// RefundCommerceOrder is your own ID for the refund.
	RefundCommerceOrder string `form:"refundCommerceOrder,required"`
	// ReceiverEmail is the email of the person receiving the money.
	ReceiverEmail string `form:"receiverEmail,required"`
	// Amount to refund.
	Amount float64 `form:"amount,required"`
	// URLCallback receives Flow's POST with the refund token whenever the
	// refund changes state; see [RefundCallbackHandler].
	URLCallback string `form:"urlCallBack,required"` // sic: Flow's capitalisation

	// CommerceTrxID is the CommerceOrder of the payment being refunded.
	CommerceTrxID string `form:"commerceTrxId"`
	// FlowTrxID is the FlowOrder of the payment being refunded.
	FlowTrxID string `form:"flowTrxId"`
}

// Refund is the status of a refund.
type Refund struct {
	Token string `json:"token"`
	// FlowRefundOrder is Flow's refund number, sent as a string or a number.
	FlowRefundOrder json.Number  `json:"flowRefundOrder"`
	Date            string       `json:"date"` // "2006-01-02 15:04:05", Chilean time
	Status          RefundStatus `json:"status"`
	Amount          Amount       `json:"amount"`
	Fee             Amount       `json:"fee"`
}

// Create asks Flow to refund money to a payer. The refund starts as
// [RefundCreated], and Flow calls URLCallback as it moves on.
func (s *RefundService) Create(ctx context.Context, req CreateRefundRequest) (*Refund, error) {
	return post[Refund](ctx, s.c, "/refund/create", req)
}

// Cancel cancels a refund that is still pending.
func (s *RefundService) Cancel(ctx context.Context, token string) (*Refund, error) {
	return post[Refund](ctx, s.c, "/refund/cancel", param{"token", token})
}

// Status returns the refund identified by the token Flow sent to its
// URLCallback, or returned from [RefundService.Create].
func (s *RefundService) Status(ctx context.Context, token string) (*Refund, error) {
	return get[Refund](ctx, s.c, "/refund/getStatus", param{"token", token})
}

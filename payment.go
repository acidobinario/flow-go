package flow

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// PaymentService covers Flow's payment endpoints: creating payment orders
// and reading their status.
type PaymentService struct{ c *Client }

// PaymentStatus is the state of a payment order.
type PaymentStatus int

// Payment order states.
const (
	PaymentPending   PaymentStatus = 1 // pendiente de pago
	PaymentPaid      PaymentStatus = 2 // pagada
	PaymentRejected  PaymentStatus = 3 // rechazada
	PaymentCancelled PaymentStatus = 4 // anulada
)

// String returns the status in English, such as "paid".
func (s PaymentStatus) String() string {
	switch s {
	case PaymentPending:
		return "pending"
	case PaymentPaid:
		return "paid"
	case PaymentRejected:
		return "rejected"
	case PaymentCancelled:
		return "cancelled"
	}
	return "PaymentStatus(" + strconv.Itoa(int(s)) + ")"
}

// UnmarshalJSON accepts the status as a number or a numeric string.
func (s *PaymentStatus) UnmarshalJSON(b []byte) error { return unmarshalInt(b, s) }

// PaymentMethodAll lets the payer choose any payment method enabled on the
// account. The IDs of the individual methods depend on the account and are
// listed in the Flow dashboard under "Medios de pago".
const PaymentMethodAll = 9

// CreatePaymentRequest holds the parameters of payment/create.
type CreatePaymentRequest struct {
	// CommerceOrder is your own order ID. Flow rejects an ID it has seen
	// before, so add a suffix when you retry an order.
	CommerceOrder string `form:"commerceOrder,required"`
	// Subject describes the purchase.
	Subject string `form:"subject,required"`
	// Amount to charge, in Currency. CLP has no decimals.
	Amount float64 `form:"amount,required"`
	// Email of the payer.
	Email string `form:"email,required"`
	// URLConfirmation receives Flow's server-to-server POST with the token
	// once the payment settles; see [ConfirmationHandler].
	URLConfirmation string `form:"urlConfirmation,required"`
	// URLReturn is where Flow sends the payer's browser, as a POST carrying
	// the token, when they leave the payment page.
	URLReturn string `form:"urlReturn,required"`

	// Currency of the order. Flow uses CLP when it is empty.
	Currency string `form:"currency"`
	// PaymentMethod sends the payer straight to one method; see
	// [PaymentMethodAll].
	PaymentMethod int `form:"paymentMethod"`
	// Optional is extra data kept with the payment and returned in its
	// status, such as {"rut": "9999999-9"}.
	Optional map[string]string `form:"optional"`
	// Timeout is how long the order can be paid. Unset, it never expires.
	Timeout time.Duration `form:"timeout"`
	// CheckoutTimeout is how long the payer has to choose a payment method.
	CheckoutTimeout time.Duration `form:"checkout_timeout"`
	// MerchantID is the associated merchant (integrator accounts only).
	MerchantID string `form:"merchantId"`
	// PaymentCurrency is the currency the payer is expected to pay in.
	PaymentCurrency string `form:"payment_currency"`
}

// CreatePaymentEmailRequest holds the parameters of payment/createEmail.
// This endpoint has no paymentMethod: PaymentMethod is not sent.
type CreatePaymentEmailRequest struct {
	CreatePaymentRequest
	// ForwardDaysAfter is the number of days after which Flow emails a
	// reminder if the order is still unpaid.
	ForwardDaysAfter int `form:"forward_days_after"`
	// ForwardTimes is how many reminders Flow sends.
	ForwardTimes int `form:"forward_times"`
}

// PaymentOrder is a payment order Flow created.
type PaymentOrder struct {
	URL       string `json:"url"`
	Token     string `json:"token"`
	FlowOrder int64  `json:"flowOrder"`
}

// RedirectURL is the payment page to send the payer to.
func (o *PaymentOrder) RedirectURL() string { return redirectURL(o.URL, o.Token) }

func redirectURL(base, token string) string { return base + "?token=" + url.QueryEscape(token) }

// Payment is the status of a payment order.
type Payment struct {
	FlowOrder     int64         `json:"flowOrder"`
	CommerceOrder string        `json:"commerceOrder"`
	RequestDate   string        `json:"requestDate"` // "2006-01-02 15:04:05", Chilean time
	Status        PaymentStatus `json:"status"`
	Subject       string        `json:"subject"`
	Currency      string        `json:"currency"`
	Amount        Amount        `json:"amount"`
	Payer         string        `json:"payer"` // the payer's email
	Optional      Optional      `json:"optional"`
	PendingInfo   *PendingInfo  `json:"pending_info"`
	PaymentData   *PaymentData  `json:"paymentData"`
	MerchantID    string        `json:"merchantId"`
	// LastError is only returned by the Extended status endpoints.
	LastError *PaymentError `json:"lastError"`
}

// PendingInfo describes a payment voucher waiting to be paid, such as cash
// at a Servipag counter.
type PendingInfo struct {
	Media string `json:"media"`
	Date  string `json:"date"`
}

// PaymentData describes the payment that settled an order.
type PaymentData struct {
	Date           string `json:"date"`
	Media          string `json:"media"` // e.g. "webpay"
	ConversionDate string `json:"conversionDate"`
	ConversionRate Amount `json:"conversionRate"`
	Amount         Amount `json:"amount"`
	Currency       string `json:"currency"`
	Fee            Amount `json:"fee"`
	Balance        Amount `json:"balance"`
	TransferDate   string `json:"transferDate"`

	// The fields below are only returned by the Extended status endpoints.
	MediaType         string `json:"mediaType"` // e.g. "Crédito"
	CardLast4Numbers  string `json:"cardLast4Numbers"`
	CardNumber        string `json:"cardNumber"` // masked: "457630 **** **** 9876"
	Taxes             Amount `json:"taxes"`
	Installments      int    `json:"installments"`
	AuthorizationCode string `json:"autorizationCode"` // sic: Flow's spelling
}

// PaymentError is the last failed payment attempt on an order.
type PaymentError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	MedioCode string `json:"medioCode"`
}

// PaymentListOptions selects the payments of a day.
type PaymentListOptions struct {
	Date time.Time `form:"date,required"`
	ListOptions
}

// Create creates a payment order. Send the payer to
// [PaymentOrder.RedirectURL] to pay it.
func (s *PaymentService) Create(ctx context.Context, req CreatePaymentRequest) (*PaymentOrder, error) {
	return post[PaymentOrder](ctx, s.c, "/payment/create", req)
}

// CreateEmail creates a payment order and has Flow email the payment link to
// the payer.
func (s *PaymentService) CreateEmail(ctx context.Context, req CreatePaymentEmailRequest) (*PaymentOrder, error) {
	req.PaymentMethod = 0
	return post[PaymentOrder](ctx, s.c, "/payment/createEmail", req)
}

// Status returns the payment order identified by the token Flow sent to
// urlConfirmation or urlReturn.
func (s *PaymentService) Status(ctx context.Context, token string) (*Payment, error) {
	return get[Payment](ctx, s.c, "/payment/getStatus", param{"token", token})
}

// StatusExtended is [PaymentService.Status] plus card details and the last
// failed attempt.
func (s *PaymentService) StatusExtended(ctx context.Context, token string) (*Payment, error) {
	return get[Payment](ctx, s.c, "/payment/getStatusExtended", param{"token", token})
}

// StatusByCommerceOrder returns the payment order with your own order ID.
func (s *PaymentService) StatusByCommerceOrder(ctx context.Context, commerceOrder string) (*Payment, error) {
	return get[Payment](ctx, s.c, "/payment/getStatusByCommerceId", param{"commerceId", commerceOrder})
}

// StatusByFlowOrder returns the payment order with Flow's order number.
func (s *PaymentService) StatusByFlowOrder(ctx context.Context, flowOrder int64) (*Payment, error) {
	return get[Payment](ctx, s.c, "/payment/getStatusByFlowOrder", idParam("flowOrder", flowOrder))
}

// StatusByFlowOrderExtended is [PaymentService.StatusByFlowOrder] plus card
// details and the last failed attempt.
func (s *PaymentService) StatusByFlowOrderExtended(ctx context.Context, flowOrder int64) (*Payment, error) {
	return get[Payment](ctx, s.c, "/payment/getStatusByFlowOrderExtended", idParam("flowOrder", flowOrder))
}

// List returns one page of the payments received on a day. Use [All] to
// iterate over every page.
func (s *PaymentService) List(ctx context.Context, opts PaymentListOptions) (*Page[Payment], error) {
	return get[Page[Payment]](ctx, s.c, "/payment/getPayments", opts)
}

// Transactions returns one page of the transactions made on a day. Use [All]
// to iterate over every page.
func (s *PaymentService) Transactions(ctx context.Context, opts PaymentListOptions) (*Page[Payment], error) {
	return get[Page[Payment]](ctx, s.c, "/payment/getTransactions", opts)
}

// idParam is a required numeric ID; 0 counts as missing.
func idParam(key string, id int64) param {
	if id == 0 {
		return param{key, ""}
	}
	return param{key, strconv.FormatInt(id, 10)}
}

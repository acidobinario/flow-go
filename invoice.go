package flow

import (
	"context"
	"time"
)

// InvoiceService covers Flow's invoices ("importes"): what a subscription
// bills each period.
type InvoiceService struct{ c *Client }

// InvoiceStatus is the state of an invoice.
type InvoiceStatus int

// Invoice states.
const (
	InvoiceUnpaid    InvoiceStatus = 0
	InvoicePaid      InvoiceStatus = 1
	InvoiceCancelled InvoiceStatus = 2
)

// UnmarshalJSON accepts the status as a number or a numeric string.
func (s *InvoiceStatus) UnmarshalJSON(b []byte) error { return unmarshalInt(b, s) }

// Invoice is what a subscription bills for a period.
type Invoice struct {
	ID             int64  `json:"id"`
	SubscriptionID string `json:"subscriptionId"`
	CustomerID     string `json:"customerId"`
	Created        string `json:"created"`
	Subject        string `json:"subject"`
	Currency       string `json:"currency"`
	Amount         Amount `json:"amount"`
	PeriodStart    string `json:"period_start"`
	PeriodEnd      string `json:"period_end"`
	AttemptCount   int    `json:"attemp_count"` // sic: Flow's spelling
	// Attempted is true when Flow will try to charge the invoice.
	Attempted       Bool          `json:"attemped"`
	NextAttemptDate string        `json:"next_attemp_date"`
	DueDate         string        `json:"due_date"`
	Status          InvoiceStatus `json:"status"`
	// Error is true when the last charge attempt failed.
	Error            Bool            `json:"error"`
	ErrorDate        string          `json:"errorDate"`
	ErrorDescription string          `json:"errorDescription"`
	Items            []InvoiceItem   `json:"items"`
	Payment          *Payment        `json:"payment"`
	OutsidePayment   *OutsidePayment `json:"outsidePayment"`
	// PaymentLink is the payment page while the invoice is unpaid.
	PaymentLink    string          `json:"paymentLink"`
	ChargeAttempts []ChargeAttempt `json:"chargeAttemps"`
}

// InvoiceItem is a line of an invoice.
type InvoiceItem struct {
	ID       int64  `json:"id"`
	Subject  string `json:"subject"`
	Type     int    `json:"type"` // 1 plan, 2 discount, 3 pending item, 9 other
	Currency string `json:"currency"`
	Amount   Amount `json:"amount"`
}

// OutsidePayment is a payment registered outside Flow.
type OutsidePayment struct {
	Date    string `json:"date"`
	Comment string `json:"comment"`
}

// InvoiceListOptions filters [InvoiceService.Overdue].
type InvoiceListOptions struct {
	ListOptions
	// Filter matches the invoice's subject.
	Filter string `form:"filter"`
	PlanID string `form:"planId"`
}

// Get returns an invoice.
func (s *InvoiceService) Get(ctx context.Context, invoiceID int64) (*Invoice, error) {
	return get[Invoice](ctx, s.c, "/invoice/get", idParam("invoiceId", invoiceID))
}

// Cancel cancels an unpaid invoice.
func (s *InvoiceService) Cancel(ctx context.Context, invoiceID int64) (*Invoice, error) {
	return post[Invoice](ctx, s.c, "/invoice/cancel", idParam("invoiceId", invoiceID))
}

// OutsidePayment marks an invoice as paid outside Flow.
func (s *InvoiceService) OutsidePayment(ctx context.Context, invoiceID int64, date time.Time, comment string) (*Invoice, error) {
	return post[Invoice](ctx, s.c, "/invoice/outsidePayment", struct {
		InvoiceID int64     `form:"invoiceId,required"`
		Date      time.Time `form:"date,required"`
		Comment   string    `form:"comment"`
	}{invoiceID, date, comment})
}

// Overdue returns one page of overdue invoices. Use [All] to iterate over
// every page.
func (s *InvoiceService) Overdue(ctx context.Context, opts InvoiceListOptions) (*Page[Invoice], error) {
	return get[Page[Invoice]](ctx, s.c, "/invoice/getOverDue", opts)
}

// RetryToCollect tries again to charge an overdue invoice.
func (s *InvoiceService) RetryToCollect(ctx context.Context, invoiceID int64) (*Invoice, error) {
	return post[Invoice](ctx, s.c, "/invoice/retryToCollect", idParam("invoiceId", invoiceID))
}

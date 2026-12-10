package flow

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// CustomerService covers Flow's customer endpoints: customers, their
// registered cards, and charges against them.
type CustomerService struct{ c *Client }

// CustomerStatus is the state of a customer.
type CustomerStatus int

// Customer states.
const (
	CustomerDeleted CustomerStatus = 0
	CustomerActive  CustomerStatus = 1
)

// UnmarshalJSON accepts the status as a number or a numeric string.
func (s *CustomerStatus) UnmarshalJSON(b []byte) error { return unmarshalInt(b, s) }

// Customer is a customer you can charge or subscribe.
type Customer struct {
	CustomerID      string         `json:"customerId"`
	Created         string         `json:"created"`
	Email           string         `json:"email"`
	Name            string         `json:"name"`
	PayMode         string         `json:"pay_mode"` // "auto" or "manual"
	CreditCardType  string         `json:"creditCardType"`
	Last4CardDigits string         `json:"last4CardDigits"`
	ExternalID      string         `json:"externalId"`
	Status          CustomerStatus `json:"status"`
	RegisterDate    string         `json:"registerDate"`
}

// CreateCustomerRequest holds the parameters of customer/create.
type CreateCustomerRequest struct {
	Name  string `form:"name,required"`
	Email string `form:"email,required"`
	// ExternalID is your own ID for the customer.
	ExternalID string `form:"externalId,required"`
}

// EditCustomerRequest holds the parameters of customer/edit. Empty fields
// are left as they are.
type EditCustomerRequest struct {
	CustomerID string `form:"customerId,required"`
	Name       string `form:"name"`
	Email      string `form:"email"`
	ExternalID string `form:"externalId"`
}

// CustomerListOptions filters [CustomerService.List].
type CustomerListOptions struct {
	ListOptions
	// Filter matches the customer's name.
	Filter string          `form:"filter"`
	Status *CustomerStatus `form:"status"`
}

// Registration is a card registration started with
// [CustomerService.Register].
type Registration struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// RedirectURL is the page where the customer registers their card.
func (r *Registration) RedirectURL() string { return redirectURL(r.URL, r.Token) }

// RegisterResult is the outcome of a card registration.
type RegisterResult struct {
	// Status is true when the card was registered.
	Status          Bool   `json:"status"`
	CustomerID      string `json:"customerId"`
	CreditCardType  string `json:"creditCardType"`
	Last4CardDigits string `json:"last4CardDigits"`
	CardNumber      string `json:"cardNumber"` // masked: "457630 **** **** 0366"
	IssuerBank      string `json:"issuerBank"`
}

// ChargeRequest holds the parameters of customer/charge, a charge to the
// customer's registered card.
type ChargeRequest struct {
	CustomerID    string            `form:"customerId,required"`
	Amount        float64           `form:"amount,required"`
	Subject       string            `form:"subject,required"`
	CommerceOrder string            `form:"commerceOrder,required"`
	Currency      string            `form:"currency"`
	Optional      map[string]string `form:"optionals"` // sic: plural here
}

// CollectType is how Flow collects a charge.
type CollectType int

// Collect types.
const (
	CollectAutomatic CollectType = 1 // charged to the registered card
	CollectLink      CollectType = 2 // payment link
	CollectEmail     CollectType = 3 // payment link sent by email
)

// UnmarshalJSON accepts the type as a number or a numeric string.
func (t *CollectType) UnmarshalJSON(b []byte) error { return unmarshalInt(b, t) }

// CollectRequest holds the parameters of customer/collect: Flow charges the
// registered card if there is one, and otherwise issues a payment link.
type CollectRequest struct {
	CustomerID      string  `form:"customerId,required"`
	CommerceOrder   string  `form:"commerceOrder,required"`
	Subject         string  `form:"subject,required"`
	Amount          float64 `form:"amount,required"`
	URLConfirmation string  `form:"urlConfirmation,required"`
	URLReturn       string  `form:"urlReturn,required"`

	Currency      string `form:"currency"`
	PaymentMethod int    `form:"paymentMethod"`
	// ByEmail has Flow email the payment link.
	ByEmail          bool `form:"byEmail"`
	ForwardDaysAfter int  `form:"forward_days_after"`
	ForwardTimes     int  `form:"forward_times"`
	// IgnoreAutoCharging issues a payment link even when the customer has a
	// registered card.
	IgnoreAutoCharging bool              `form:"ignore_auto_charging"`
	Optional           map[string]string `form:"optionals"`
	Timeout            time.Duration     `form:"timeout"`
}

// CollectResponse is the result of [CustomerService.Collect]. Status says
// whether the charge was issued, not whether it was paid.
type CollectResponse struct {
	Type          CollectType `json:"type"`
	CommerceOrder string      `json:"commerceOrder"`
	FlowOrder     int64       `json:"flowOrder"`
	URL           string      `json:"url"`
	Token         string      `json:"token"`
	Status        int         `json:"status"`
	PaymentResult *Payment    `json:"paymenResult"` // sic: Flow's spelling
}

// RedirectURL is the payment page for link collects; automatic charges have
// none.
func (r *CollectResponse) RedirectURL() string {
	if r.URL == "" {
		return ""
	}
	return redirectURL(r.URL, r.Token)
}

// CollectRow is one charge of a [BatchCollectRequest].
type CollectRow struct {
	CustomerID    string            `json:"customerId"`
	CommerceOrder string            `json:"commerceOrder"`
	Subject       string            `json:"subject"`
	Amount        float64           `json:"amount"`
	Currency      string            `json:"currency,omitempty"`
	PaymentMethod int               `json:"paymentMethod,omitempty"`
	Optional      map[string]string `json:"-"`
}

// MarshalJSON writes Optional as a string holding JSON, as Flow expects.
func (r CollectRow) MarshalJSON() ([]byte, error) {
	type row CollectRow
	out := struct {
		row
		Optional string `json:"optional,omitempty"`
	}{row: row(r)}
	if len(r.Optional) > 0 {
		b, _ := json.Marshal(r.Optional) // a map of strings always encodes
		out.Optional = string(b)
	}
	return json.Marshal(out)
}

// BatchCollectRequest holds the parameters of customer/batchCollect.
type BatchCollectRequest struct {
	// URLCallback receives the batch token when Flow has processed the
	// batch; read it with [CustomerService.BatchCollectStatus].
	URLCallback     string       `form:"urlCallBack,required"`
	URLConfirmation string       `form:"urlConfirmation,required"`
	URLReturn       string       `form:"urlReturn,required"`
	Rows            []CollectRow `form:"batchRows,required"`

	ByEmail          bool          `form:"byEmail"`
	ForwardDaysAfter int           `form:"forward_days_after"`
	ForwardTimes     int           `form:"forward_times"`
	Timeout          time.Duration `form:"timeout"`
}

// BatchCollectResponse is the receipt of a batch collect.
type BatchCollectResponse struct {
	Token        string            `json:"token"`
	ReceivedRows int               `json:"receivedRows"`
	AcceptedRows int               `json:"acceptedRows"`
	RejectedRows []RejectedCollect `json:"rejectedRows"`
}

// RejectedCollect is a batch row Flow refused.
type RejectedCollect struct {
	CustomerID    string `json:"customerId"`
	CommerceOrder string `json:"commerceOrder"`
	RowNumber     int    `json:"rowNumber"`
	Parameter     string `json:"parameter"`
	ErrorCode     int    `json:"errorCode"`
	ErrorMsg      string `json:"errorMsg"`
}

// BatchCollectStatus is the progress of a batch collect.
type BatchCollectStatus struct {
	Token         string          `json:"token"`
	CreatedDate   string          `json:"createdDate"`
	ProcessedDate string          `json:"processedDate"`
	Status        string          `json:"status"` // created, processing, processed, error
	CollectRows   []CollectStatus `json:"collectRows"`
}

// CollectStatus is the result of one batch row.
type CollectStatus struct {
	CommerceOrder string      `json:"commerceOrder"`
	Type          CollectType `json:"type"`
	FlowOrder     int64       `json:"flowOrder"`
	URL           string      `json:"url"`
	Token         string      `json:"token"`
	Status        string      `json:"status"` // unprocessed, collected, uncollected
	ErrorCode     int         `json:"errorCode"`
	ErrorMsg      string      `json:"errorMsg"`
}

// ReverseChargeRequest identifies the charge to reverse: set CommerceOrder
// or FlowOrder.
type ReverseChargeRequest struct {
	CommerceOrder string `form:"commerceOrder"`
	FlowOrder     int64  `form:"flowOrder"`
}

// ReverseChargeResult is the outcome of [CustomerService.ReverseCharge].
type ReverseChargeResult struct {
	// Status is true when the charge was reversed.
	Status  Bool   `json:"status"`
	Message string `json:"message"`
}

// ChargeListOptions filters [CustomerService.Charges].
type ChargeListOptions struct {
	CustomerID string `form:"customerId,required"`
	ListOptions
	// Filter matches the charge's subject.
	Filter   string    `form:"filter"`
	FromDate time.Time `form:"fromDate"`
	Status   *int      `form:"status"`
}

// ChargeAttemptListOptions filters [CustomerService.ChargeAttempts].
type ChargeAttemptListOptions struct {
	CustomerID string `form:"customerId,required"`
	ListOptions
	// Filter matches the error description.
	Filter        string    `form:"filter"`
	FromDate      time.Time `form:"fromDate"`
	CommerceOrder string    `form:"commerceOrder"`
}

// ChargeAttempt is a failed attempt to charge a customer.
type ChargeAttempt struct {
	ID               int64  `json:"id"`
	Date             string `json:"date"`
	CustomerID       string `json:"customerId"`
	InvoiceID        int64  `json:"invoiceId"`
	CommerceOrder    string `json:"commerceOrder"`
	Currency         string `json:"currency"`
	Amount           Amount `json:"amount"`
	ErrorCode        int    `json:"errorCode"`
	ErrorDescription string `json:"errorDescription"`
}

// CustomerSubscriptionListOptions filters [CustomerService.Subscriptions].
type CustomerSubscriptionListOptions struct {
	CustomerID string `form:"customerId,required"`
	ListOptions
	// Filter matches the subscription ID.
	Filter string `form:"filter"`
}

// Create creates a customer.
func (s *CustomerService) Create(ctx context.Context, req CreateCustomerRequest) (*Customer, error) {
	return post[Customer](ctx, s.c, "/customer/create", req)
}

// Edit changes a customer's name, email or external ID.
func (s *CustomerService) Edit(ctx context.Context, req EditCustomerRequest) (*Customer, error) {
	return post[Customer](ctx, s.c, "/customer/edit", req)
}

// Delete deletes a customer. Flow refuses while the customer has active
// subscriptions or unpaid invoices.
func (s *CustomerService) Delete(ctx context.Context, customerID string) (*Customer, error) {
	return post[Customer](ctx, s.c, "/customer/delete", param{"customerId", customerID})
}

// Get returns a customer.
func (s *CustomerService) Get(ctx context.Context, customerID string) (*Customer, error) {
	return get[Customer](ctx, s.c, "/customer/get", param{"customerId", customerID})
}

// List returns one page of customers. Use [All] to iterate over every page.
func (s *CustomerService) List(ctx context.Context, opts CustomerListOptions) (*Page[Customer], error) {
	return get[Page[Customer]](ctx, s.c, "/customer/list", opts)
}

// Register starts a card registration. Send the customer to
// [Registration.RedirectURL]; Flow then POSTs a token to urlReturn, which
// [CustomerService.RegisterStatus] turns into the result.
func (s *CustomerService) Register(ctx context.Context, customerID, urlReturn string) (*Registration, error) {
	return post[Registration](ctx, s.c, "/customer/register", struct {
		CustomerID string `form:"customerId,required"`
		URLReturn  string `form:"url_return,required"`
	}{customerID, urlReturn})
}

// RegisterStatus returns the result of a card registration.
func (s *CustomerService) RegisterStatus(ctx context.Context, token string) (*RegisterResult, error) {
	return get[RegisterResult](ctx, s.c, "/customer/getRegisterStatus", param{"token", token})
}

// Unregister removes the customer's registered card.
func (s *CustomerService) Unregister(ctx context.Context, customerID string) (*Customer, error) {
	return post[Customer](ctx, s.c, "/customer/unRegister", param{"customerId", customerID})
}

// Charge charges the customer's registered card right away.
func (s *CustomerService) Charge(ctx context.Context, req ChargeRequest) (*Payment, error) {
	return post[Payment](ctx, s.c, "/customer/charge", req)
}

// Collect charges the customer's registered card or, without one, issues a
// payment link.
func (s *CustomerService) Collect(ctx context.Context, req CollectRequest) (*CollectResponse, error) {
	return post[CollectResponse](ctx, s.c, "/customer/collect", req)
}

// BatchCollect sends many collects at once. Flow processes them later and
// calls URLCallback when done.
func (s *CustomerService) BatchCollect(ctx context.Context, req BatchCollectRequest) (*BatchCollectResponse, error) {
	return post[BatchCollectResponse](ctx, s.c, "/customer/batchCollect", req)
}

// BatchCollectStatus returns the progress of a batch collect.
func (s *CustomerService) BatchCollectStatus(ctx context.Context, token string) (*BatchCollectStatus, error) {
	return get[BatchCollectStatus](ctx, s.c, "/customer/getBatchCollectStatus", param{"token", token})
}

// ReverseCharge reverses a card charge. Flow only allows it within 24 hours
// of the charge.
func (s *CustomerService) ReverseCharge(ctx context.Context, req ReverseChargeRequest) (*ReverseChargeResult, error) {
	if req.CommerceOrder == "" && req.FlowOrder == 0 {
		return nil, errors.New("flow: /customer/reverseCharge: CommerceOrder or FlowOrder is required")
	}
	return post[ReverseChargeResult](ctx, s.c, "/customer/reverseCharge", req)
}

// Charges returns one page of a customer's charges.
func (s *CustomerService) Charges(ctx context.Context, opts ChargeListOptions) (*Page[Payment], error) {
	return get[Page[Payment]](ctx, s.c, "/customer/getCharges", opts)
}

// ChargeAttempts returns one page of a customer's failed charge attempts.
func (s *CustomerService) ChargeAttempts(ctx context.Context, opts ChargeAttemptListOptions) (*Page[ChargeAttempt], error) {
	return get[Page[ChargeAttempt]](ctx, s.c, "/customer/getChargeAttemps", opts)
}

// Subscriptions returns one page of a customer's subscriptions.
func (s *CustomerService) Subscriptions(ctx context.Context, opts CustomerSubscriptionListOptions) (*Page[Subscription], error) {
	return get[Page[Subscription]](ctx, s.c, "/customer/getSubscriptions", opts)
}

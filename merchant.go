package flow

import "context"

// MerchantService covers associated merchants, for integrator accounts that
// collect on behalf of other businesses.
type MerchantService struct{ c *Client }

// MerchantStatus is the approval state of an associated merchant.
type MerchantStatus int

// Merchant states.
const (
	MerchantPending  MerchantStatus = 0
	MerchantApproved MerchantStatus = 1
	MerchantRejected MerchantStatus = 2
)

// UnmarshalJSON accepts the status as a number or a numeric string.
func (s *MerchantStatus) UnmarshalJSON(b []byte) error { return unmarshalInt(b, s) }

// Merchant is an associated merchant.
type Merchant struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	URL        string         `json:"url"`
	CreateDate string         `json:"createdate"` // "02-01-2006 15:04"
	Status     MerchantStatus `json:"status"`
	VerifyDate string         `json:"verifydate"`
}

// MerchantRequest holds the parameters of merchant/create and
// merchant/edit.
type MerchantRequest struct {
	ID   string `form:"id,required"`
	Name string `form:"name,required"`
	URL  string `form:"url,required"`
}

// MerchantListOptions filters [MerchantService.List].
type MerchantListOptions struct {
	ListOptions
	// Filter matches the merchant's name.
	Filter string          `form:"filter"`
	Status *MerchantStatus `form:"status"`
}

// MerchantDeleteResult is the outcome of [MerchantService.Delete].
type MerchantDeleteResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// Create registers an associated merchant. Flow reviews it before it can be
// used: see [Merchant.Status].
func (s *MerchantService) Create(ctx context.Context, req MerchantRequest) (*Merchant, error) {
	return post[Merchant](ctx, s.c, "/merchant/create", req)
}

// Edit changes an associated merchant.
func (s *MerchantService) Edit(ctx context.Context, req MerchantRequest) (*Merchant, error) {
	return post[Merchant](ctx, s.c, "/merchant/edit", req)
}

// Delete deletes an associated merchant.
func (s *MerchantService) Delete(ctx context.Context, id string) (*MerchantDeleteResult, error) {
	return post[MerchantDeleteResult](ctx, s.c, "/merchant/delete", param{"id", id})
}

// Get returns an associated merchant.
func (s *MerchantService) Get(ctx context.Context, id string) (*Merchant, error) {
	return get[Merchant](ctx, s.c, "/merchant/get", param{"id", id})
}

// List returns one page of associated merchants. Use [All] to iterate over
// every page.
func (s *MerchantService) List(ctx context.Context, opts MerchantListOptions) (*Page[Merchant], error) {
	return get[Page[Merchant]](ctx, s.c, "/merchant/list", opts)
}

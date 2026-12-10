package flow

import (
	"context"
	"time"
)

// CouponService covers Flow's discount coupons for subscriptions.
type CouponService struct{ c *Client }

// Coupon is a discount for subscriptions or customers: a percentage
// (PercentOff) or a fixed Amount in Currency.
type Coupon struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	PercentOff Amount `json:"percent_off"`
	Currency   string `json:"currency"`
	Amount     Amount `json:"amount"`
	Created    string `json:"created"`
	// Duration is 1 when the coupon applies Times times, 0 when it has no
	// end.
	Duration       int    `json:"duration"`
	Times          int    `json:"times"`
	MaxRedemptions int    `json:"max_redemptions"`
	Expires        string `json:"expires"`
	Status         int    `json:"status"` // 1 active, 0 inactive
	// DiscountScope is what a percentage applies to when the subscription
	// has additional items.
	DiscountScope int `json:"discount_scope"`
	Redemptions   int `json:"redemtions"` // sic: Flow's spelling
}

// CreateCouponRequest holds the parameters of coupon/create. Set PercentOff
// for a percentage coupon, or Amount and Currency for a fixed one.
type CreateCouponRequest struct {
	Name string `form:"name,required"`
	// PercentOff is between 0 and 100, with up to 2 decimals.
	PercentOff float64 `form:"percent_off"`
	Currency   string  `form:"currency"`
	Amount     float64 `form:"amount"`
	// Limited makes the coupon apply only Times times (Flow's "duration").
	Limited bool `form:"duration"`
	Times   int  `form:"times"`
	// MaxRedemptions is how many times the coupon can be applied in total.
	MaxRedemptions int       `form:"max_redemptions"`
	Expires        time.Time `form:"expires"`
}

// CouponListOptions filters [CouponService.List].
type CouponListOptions struct {
	ListOptions
	// Filter matches the coupon's name.
	Filter string `form:"filter"`
	Status *int   `form:"status"`
}

// Create creates a coupon.
func (s *CouponService) Create(ctx context.Context, req CreateCouponRequest) (*Coupon, error) {
	return post[Coupon](ctx, s.c, "/coupon/create", req)
}

// Edit renames a coupon, the only change Flow allows.
func (s *CouponService) Edit(ctx context.Context, couponID int64, name string) (*Coupon, error) {
	return post[Coupon](ctx, s.c, "/coupon/edit", struct {
		CouponID int64  `form:"couponId,required"`
		Name     string `form:"name,required"`
	}{couponID, name})
}

// Delete deletes a coupon.
func (s *CouponService) Delete(ctx context.Context, couponID int64) (*Coupon, error) {
	return post[Coupon](ctx, s.c, "/coupon/delete", idParam("couponId", couponID))
}

// Get returns a coupon.
func (s *CouponService) Get(ctx context.Context, couponID int64) (*Coupon, error) {
	return get[Coupon](ctx, s.c, "/coupon/get", idParam("couponId", couponID))
}

// List returns one page of coupons. Use [All] to iterate over every page.
func (s *CouponService) List(ctx context.Context, opts CouponListOptions) (*Page[Coupon], error) {
	return get[Page[Coupon]](ctx, s.c, "/coupon/list", opts)
}

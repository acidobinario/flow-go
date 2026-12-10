package flow

import (
	"context"
	"encoding/json"
	"time"
)

// SubscriptionService covers Flow's subscriptions: a customer on a plan.
type SubscriptionService struct{ c *Client }

// SubscriptionStatus is the state of a subscription.
type SubscriptionStatus int

// Subscription states.
const (
	SubscriptionInactive  SubscriptionStatus = 0 // not started yet
	SubscriptionActive    SubscriptionStatus = 1
	SubscriptionTrial     SubscriptionStatus = 2
	SubscriptionCancelled SubscriptionStatus = 4
)

// UnmarshalJSON accepts the status as a number or a numeric string.
func (s *SubscriptionStatus) UnmarshalJSON(b []byte) error { return unmarshalInt(b, s) }

// Subscription is a customer subscribed to a plan.
type Subscription struct {
	SubscriptionID         string `json:"subscriptionId"`
	ExternalSubscriptionID string `json:"external_subscription_id"`
	PlanID                 string `json:"planId"`
	PlanName               string `json:"plan_name"`
	CustomerID             string `json:"customerId"`
	Created                string `json:"created"`
	SubscriptionStart      string `json:"subscription_start"`
	SubscriptionEnd        string `json:"subscription_end"` // empty when it has no end
	PeriodStart            string `json:"period_start"`
	PeriodEnd              string `json:"period_end"`
	NextInvoiceDate        string `json:"next_invoice_date"`
	TrialPeriodDays        int    `json:"trial_period_days"`
	TrialStart             string `json:"trial_start"`
	TrialEnd               string `json:"trial_end"`
	// CancelAtPeriodEnd is true when the subscription ends with the current
	// period.
	CancelAtPeriodEnd Bool               `json:"cancel_at_period_end"`
	CancelAt          string             `json:"cancel_at"`
	PeriodsNumber     int                `json:"periods_number"`
	DaysUntilDue      int                `json:"days_until_due"`
	Status            SubscriptionStatus `json:"status"`
	DiscountBalance   Amount             `json:"discount_balance"`
	// NewPlanID is the plan of a scheduled plan change.
	NewPlanID                  json.Number `json:"newPlanId"`
	NewPlanScheduledChangeDate string      `json:"new_plan_scheduled_change_date"`
	InNewPlanNextAttemptDate   string      `json:"in_new_plan_next_attempt_date"`
	// Morose is true when one or more invoices are overdue.
	Morose   Bool                   `json:"morose"`
	Discount *Discount              `json:"discount"`
	Invoices []Invoice              `json:"invoices"`
	Items    []SubscriptionLineItem `json:"items"`
}

// SubscriptionLineItem is an additional item applied to a subscription.
type SubscriptionLineItem struct {
	SubscriptionItemID int64  `json:"s_item_id"`
	ItemID             int64  `json:"item_id"`
	Name               string `json:"name"`
	Currency           string `json:"currency"`
	Amount             Amount `json:"amount"`
	Quantity           int    `json:"quantity"`
	TotalAmount        Amount `json:"totalAmount"` // Amount × Quantity
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

// Discount is a coupon applied to a subscription or a customer.
type Discount struct {
	ID      int64   `json:"id"`
	Type    string  `json:"type"` // "Subscription discount" or "Customer discount"
	Created string  `json:"created"`
	Start   string  `json:"start"`
	End     string  `json:"end"`
	Deleted string  `json:"deleted"`
	Status  int     `json:"status"` // 1 active, 0 inactive
	Coupon  *Coupon `json:"coupon"`
}

// CreateSubscriptionRequest holds the parameters of subscription/create.
type CreateSubscriptionRequest struct {
	PlanID     string    `form:"planId,required"`
	CustomerID string    `form:"customerId,required"`
	Start      time.Time `form:"subscription_start"`
	CouponID   int64     `form:"couponId"`
	// TrialPeriodDays overrides the plan's trial; nil keeps it.
	TrialPeriodDays *int `form:"trial_period_days"`
	// PeriodsNumber overrides the plan's number of periods.
	PeriodsNumber int `form:"periods_number"`
	// AdditionalItemIDs are subscription items to add.
	AdditionalItemIDs []int64 `form:"planAdditionalList"`
	// ExternalID is your own unique ID for the subscription, up to 100
	// characters.
	ExternalID string `form:"external_subscription_id"`
}

// SubscriptionListOptions filters [SubscriptionService.List].
type SubscriptionListOptions struct {
	PlanID string `form:"planId,required"`
	ListOptions
	// Filter matches the customer's name.
	Filter string              `form:"filter"`
	Status *SubscriptionStatus `form:"status"`
}

// ChangePlanRequest holds the parameters of subscription/changePlan and
// subscription/changePlanPreview.
type ChangePlanRequest struct {
	SubscriptionID string `form:"subscriptionId,required"`
	NewPlanID      string `form:"newPlanId,required"`
	// StartDate is when the change happens, within the current billing
	// period. Unset, Flow picks it.
	StartDate time.Time `form:"startDateOfNewPlan"`
}

// PlanChange is a scheduled plan change.
type PlanChange struct {
	StartDateOfNewPlan string `json:"start_date_of_new_plan"`
	NewAmount          Amount `json:"new_amount"`
	NewCurrency        string `json:"new_currency"`
	NewPlanID          string `json:"new_plan_id"`
	// Balance is the prorated difference: negative is a discount, positive a
	// charge made when the plan changes.
	Balance     Amount `json:"balance"`
	OldAmount   Amount `json:"old_amount"`
	OldCurrency string `json:"old_currency"`
	OldPlanID   string `json:"old_plan_id"`
}

// PlanChangePreview is what a plan change would cost.
type PlanChangePreview struct {
	Balance struct {
		Amount                  Amount `json:"amount"`
		CreditExpirationDate    string `json:"credit_expiration_date"`
		CreditExpirationAmount  Amount `json:"credit_expiration_amount"`
		CreditExpirationWarning string `json:"credit_expiration_warning"`
	} `json:"balance"`
	NextInvoiceDate string          `json:"next_invoice_date"`
	OldPlan         PlanChangeTerms `json:"old_plan"`
	NewPlan         PlanChangeTerms `json:"new_plan"`
}

// PlanChangeTerms describes one side of a plan change.
type PlanChangeTerms struct {
	Name          string   `json:"name"`
	Currency      string   `json:"currency"`
	Amount        Amount   `json:"amount"`
	Interval      Interval `json:"interval"`
	IntervalCount Amount   `json:"interval_count"`
	PeriodsNumber int      `json:"periods_number"`
}

// SubscriptionItemChange is the result of adding, updating or removing an
// item on a subscription.
type SubscriptionItemChange struct {
	SubscriptionID string `json:"sub_id"`
	ItemID         int64  `json:"item_id"`
	Quantity       int    `json:"quantity"`
	Success        bool   `json:"success"`
}

// subscriptionItem addresses an item on a subscription.
type subscriptionItem struct {
	SubscriptionID string `form:"subscriptionId,required"`
	ItemID         int64  `form:"itemId,required"`
	Quantity       *int   `form:"quantity"`
}

// Create subscribes a customer to a plan.
func (s *SubscriptionService) Create(ctx context.Context, req CreateSubscriptionRequest) (*Subscription, error) {
	return post[Subscription](ctx, s.c, "/subscription/create", req)
}

// Get returns a subscription.
func (s *SubscriptionService) Get(ctx context.Context, subscriptionID string) (*Subscription, error) {
	return get[Subscription](ctx, s.c, "/subscription/get", param{"subscriptionId", subscriptionID})
}

// List returns one page of a plan's subscriptions. Use [All] to iterate
// over every page.
func (s *SubscriptionService) List(ctx context.Context, opts SubscriptionListOptions) (*Page[Subscription], error) {
	return get[Page[Subscription]](ctx, s.c, "/subscription/list", opts)
}

// ChangeTrial sets the trial days of a subscription that is still in trial.
func (s *SubscriptionService) ChangeTrial(ctx context.Context, subscriptionID string, trialDays int) (*Subscription, error) {
	return post[Subscription](ctx, s.c, "/subscription/changeTrial", struct {
		SubscriptionID string `form:"subscriptionId,required"`
		TrialDays      *int   `form:"trial_period_days"`
	}{subscriptionID, &trialDays})
}

// Update sets the subscription's external ID.
func (s *SubscriptionService) Update(ctx context.Context, subscriptionID, externalID string) (*Subscription, error) {
	return post[Subscription](ctx, s.c, "/subscription/update", struct {
		SubscriptionID string `form:"subscriptionId,required"`
		ExternalID     string `form:"external_subscription_id"`
	}{subscriptionID, externalID})
}

// Cancel cancels a subscription, at the end of the current period or right
// away.
func (s *SubscriptionService) Cancel(ctx context.Context, subscriptionID string, atPeriodEnd bool) (*Subscription, error) {
	return post[Subscription](ctx, s.c, "/subscription/cancel", struct {
		SubscriptionID string `form:"subscriptionId,required"`
		AtPeriodEnd    *bool  `form:"at_period_end"`
	}{subscriptionID, &atPeriodEnd})
}

// AddCoupon applies a coupon to a subscription.
func (s *SubscriptionService) AddCoupon(ctx context.Context, subscriptionID string, couponID int64) (*Subscription, error) {
	return post[Subscription](ctx, s.c, "/subscription/addCoupon", struct {
		SubscriptionID string `form:"subscriptionId,required"`
		CouponID       int64  `form:"couponId,required"`
	}{subscriptionID, couponID})
}

// DeleteCoupon removes the coupon from a subscription.
func (s *SubscriptionService) DeleteCoupon(ctx context.Context, subscriptionID string) (*Subscription, error) {
	return post[Subscription](ctx, s.c, "/subscription/deleteCoupon", param{"subscriptionId", subscriptionID})
}

// AddItem adds an additional item to a subscription. A quantity of 0 lets
// Flow use 1.
func (s *SubscriptionService) AddItem(ctx context.Context, subscriptionID string, itemID int64, quantity int) (*SubscriptionItemChange, error) {
	req := subscriptionItem{SubscriptionID: subscriptionID, ItemID: itemID}
	if quantity != 0 {
		req.Quantity = &quantity
	}
	return post[SubscriptionItemChange](ctx, s.c, "/subscription/addItem", req)
}

// UpdateItem sets the quantity of an item on a subscription.
func (s *SubscriptionService) UpdateItem(ctx context.Context, subscriptionID string, itemID int64, quantity int) (*SubscriptionItemChange, error) {
	return post[SubscriptionItemChange](ctx, s.c, "/subscription/updateItem",
		subscriptionItem{subscriptionID, itemID, &quantity})
}

// DeleteItem removes an item from a subscription.
func (s *SubscriptionService) DeleteItem(ctx context.Context, subscriptionID string, itemID int64) (*SubscriptionItemChange, error) {
	return post[SubscriptionItemChange](ctx, s.c, "/subscription/deleteItem",
		subscriptionItem{SubscriptionID: subscriptionID, ItemID: itemID})
}

// ChangePlan moves a subscription to another plan.
func (s *SubscriptionService) ChangePlan(ctx context.Context, req ChangePlanRequest) (*PlanChange, error) {
	return post[PlanChange](ctx, s.c, "/subscription/changePlan", req)
}

// ChangePlanPreview returns what [SubscriptionService.ChangePlan] would
// cost, without changing anything.
func (s *SubscriptionService) ChangePlanPreview(ctx context.Context, req ChangePlanRequest) (*PlanChangePreview, error) {
	return post[PlanChangePreview](ctx, s.c, "/subscription/changePlanPreview", req)
}

// ChangePlanCancel cancels a scheduled plan change. It reports whether
// Flow cancelled it.
func (s *SubscriptionService) ChangePlanCancel(ctx context.Context, subscriptionID string) (bool, error) {
	res, err := post[struct {
		Success bool `json:"success"`
	}](ctx, s.c, "/subscription/changePlanCancel", param{"subscriptionId", subscriptionID})
	if err != nil {
		return false, err
	}
	return res.Success, nil
}

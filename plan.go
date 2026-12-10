package flow

import (
	"context"
	"errors"
)

// PlanService covers Flow's subscription plans.
type PlanService struct{ c *Client }

// Interval is how often a plan bills.
type Interval int

// Billing intervals.
const (
	Daily   Interval = 1
	Weekly  Interval = 2
	Monthly Interval = 3
	Yearly  Interval = 4
)

// UnmarshalJSON accepts the interval as a number or a numeric string.
func (i *Interval) UnmarshalJSON(b []byte) error { return unmarshalInt(b, i) }

// PlanStatus is the state of a plan.
type PlanStatus int

// Plan states.
const (
	PlanDeleted PlanStatus = 0
	PlanActive  PlanStatus = 1
)

// UnmarshalJSON accepts the status as a number or a numeric string.
func (s *PlanStatus) UnmarshalJSON(b []byte) error { return unmarshalInt(b, s) }

// Plan is a subscription plan.
type Plan struct {
	PlanID          string   `json:"planId"`
	Name            string   `json:"name"`
	Currency        string   `json:"currency"`
	Amount          Amount   `json:"amount"`
	Interval        Interval `json:"interval"`
	IntervalCount   int      `json:"interval_count"`
	Created         string   `json:"created"`
	TrialPeriodDays int      `json:"trial_period_days"`
	DaysUntilDue    int      `json:"days_until_due"`
	// PeriodsNumber is how many periods the plan lasts, 0 for no end.
	PeriodsNumber         int        `json:"periods_number"`
	URLCallback           string     `json:"urlCallback"`
	ChargesRetriesNumber  int        `json:"charges_retries_number"`
	CurrencyConvertOption int        `json:"currency_convert_option"`
	Status                PlanStatus `json:"status"`
	Public                Bool       `json:"public"`
}

// PlanRequest holds the parameters of plans/create and plans/edit. Create
// needs PlanID, Name, Amount and Interval; Edit needs only PlanID and leaves
// unset fields as they are. Once a plan has subscribers Flow only lets Edit
// change TrialPeriodDays.
type PlanRequest struct {
	// PlanID is your own ID for the plan, without spaces.
	PlanID   string   `form:"planId,required"`
	Name     string   `form:"name"`
	Currency string   `form:"currency"` // CLP when unset
	Amount   float64  `form:"amount"`
	Interval Interval `form:"interval"`
	// IntervalCount multiplies Interval: Weekly with 2 bills every two weeks.
	IntervalCount   int  `form:"interval_count"`
	TrialPeriodDays *int `form:"trial_period_days"`
	// DaysUntilDue is how many days after billing an invoice is overdue.
	DaysUntilDue int `form:"days_until_due"`
	// PeriodsNumber limits how many periods the plan lasts.
	PeriodsNumber int `form:"periods_number"`
	// URLCallback receives Flow's notification of each plan payment.
	URLCallback          string `form:"urlCallback"`
	ChargesRetriesNumber int    `form:"charges_retries_number"`
	// CurrencyConvertOption is when a foreign currency converts: 1 at
	// payment, 2 when the invoice is issued.
	CurrencyConvertOption int `form:"currency_convert_option"`
}

// PlanListOptions filters [PlanService.List].
type PlanListOptions struct {
	ListOptions
	// Filter matches the plan's name.
	Filter string      `form:"filter"`
	Status *PlanStatus `form:"status"`
}

// Create creates a plan.
func (s *PlanService) Create(ctx context.Context, req PlanRequest) (*Plan, error) {
	if req.Name == "" || req.Amount == 0 || req.Interval == 0 {
		return nil, errors.New("flow: /plans/create: Name, Amount and Interval are required")
	}
	return post[Plan](ctx, s.c, "/plans/create", req)
}

// Get returns a plan.
func (s *PlanService) Get(ctx context.Context, planID string) (*Plan, error) {
	return get[Plan](ctx, s.c, "/plans/get", param{"planId", planID})
}

// Edit changes a plan.
func (s *PlanService) Edit(ctx context.Context, req PlanRequest) (*Plan, error) {
	return post[Plan](ctx, s.c, "/plans/edit", req)
}

// Delete deletes a plan. Its subscriptions are cancelled.
func (s *PlanService) Delete(ctx context.Context, planID string) (*Plan, error) {
	return post[Plan](ctx, s.c, "/plans/delete", param{"planId", planID})
}

// List returns one page of plans. Use [All] to iterate over every page.
func (s *PlanService) List(ctx context.Context, opts PlanListOptions) (*Page[Plan], error) {
	return get[Page[Plan]](ctx, s.c, "/plans/list", opts)
}

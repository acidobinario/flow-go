package flow

import "context"

// SubscriptionItemService covers Flow's additional items: charges or
// discounts added to subscriptions on top of their plan.
type SubscriptionItemService struct{ c *Client }

// SubscriptionItem is an additional item. A negative Amount is a discount.
type SubscriptionItem struct {
	ID                           int64  `json:"id"`
	Name                         string `json:"name"`
	Amount                       Amount `json:"amount"`
	Currency                     string `json:"currency"`
	AssociatedSubscriptionsCount int    `json:"associatedSubscriptionsCount"`
	Status                       int    `json:"status"` // 1 active, 0 inactive
	Created                      string `json:"created"`
}

// ChangeType says which subscriptions an item change reaches.
type ChangeType string

// Change types.
const (
	ChangeFutureOnly ChangeType = "to_future" // only subscriptions created from now on
	ChangeAll        ChangeType = "all"       // current and future subscriptions
)

// CreateSubscriptionItemRequest holds the parameters of
// subscription_item/create.
type CreateSubscriptionItemRequest struct {
	Name     string  `form:"name,required"`
	Currency string  `form:"currency,required"`
	Amount   float64 `form:"amount,required"`
}

// EditSubscriptionItemRequest holds the parameters of
// subscription_item/edit. ChangeType is required when Name or Amount is set.
type EditSubscriptionItemRequest struct {
	ItemID     int64      `form:"itemId,required"`
	Name       string     `form:"name"`
	Amount     float64    `form:"amount"`
	ChangeType ChangeType `form:"changeType"`
}

// SubscriptionItemListOptions filters [SubscriptionItemService.List].
type SubscriptionItemListOptions struct {
	ListOptions
	// Filter matches the item's name.
	Filter string `form:"filter"`
	Status *int   `form:"status"`
}

// Create creates an additional item.
func (s *SubscriptionItemService) Create(ctx context.Context, req CreateSubscriptionItemRequest) (*SubscriptionItem, error) {
	return post[SubscriptionItem](ctx, s.c, "/subscription_item/create", req)
}

// Get returns an additional item.
func (s *SubscriptionItemService) Get(ctx context.Context, itemID int64) (*SubscriptionItem, error) {
	return get[SubscriptionItem](ctx, s.c, "/subscription_item/get", idParam("itemId", itemID))
}

// Edit changes an additional item.
func (s *SubscriptionItemService) Edit(ctx context.Context, req EditSubscriptionItemRequest) (*SubscriptionItem, error) {
	return post[SubscriptionItem](ctx, s.c, "/subscription_item/edit", req)
}

// Delete deletes an additional item from the subscriptions changeType
// reaches.
func (s *SubscriptionItemService) Delete(ctx context.Context, itemID int64, changeType ChangeType) (*SubscriptionItem, error) {
	return post[SubscriptionItem](ctx, s.c, "/subscription_item/delete", struct {
		ItemID     int64      `form:"itemId,required"`
		ChangeType ChangeType `form:"changeType,required"`
	}{itemID, changeType})
}

// List returns one page of additional items. Use [All] to iterate over
// every page.
func (s *SubscriptionItemService) List(ctx context.Context, opts SubscriptionItemListOptions) (*Page[SubscriptionItem], error) {
	return get[Page[SubscriptionItem]](ctx, s.c, "/subscription_item/list", opts)
}

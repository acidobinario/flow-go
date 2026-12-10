// Package flow is a client for the API of Flow (https://www.flow.cl), the
// Chilean payment gateway.
//
// It covers the whole API, grouped as Flow's reference groups it: payments,
// refunds, customers and their cards, plans, subscriptions, additional
// items, coupons, invoices, settlements and associated merchants. Every
// request is signed with your secret key, and the HTTP handlers for Flow's
// callbacks are included.
//
// # Taking a payment
//
//  1. [PaymentService.Create] creates the order; send the payer to
//     [PaymentOrder.RedirectURL].
//  2. When the payment settles, Flow POSTs a token to urlConfirmation.
//     [ConfirmationHandler] turns it into a [Payment] with the real status.
//  3. Flow also POSTs the token to urlReturn when the payer comes back. Call
//     [PaymentService.Status] there to show the result: it may still be
//     [PaymentPending] for slow methods such as cash.
//
// Callbacks only carry a token and are not signed. The status always comes
// from Flow's API, never from the request.
//
// # Lists
//
// List methods return one [Page]. [All] walks every page of any of them:
//
//	for c, err := range flow.All(ctx, client.Customers.List, flow.CustomerListOptions{}) {
//
// # Flow's quirks
//
// Flow's responses are not always typed as documented: numbers arrive as
// strings, flags as 0/1, "optional" as an object or a string holding one.
// [Amount], [Bool], [Optional], [Page] and the status types accept every
// form seen. Field names keep Flow's spelling in their JSON tags
// ("autorizationCode", "paymenResult") and fix it in Go.
//
// API reference: https://developers.flow.cl/api
package flow

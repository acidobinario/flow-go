<p align="center">
  <img src="assets/logo.png" alt="The Go gopher peeking over the word flow" width="280">
</p>

# flow-go

[![Go Reference](https://pkg.go.dev/badge/github.com/acidobinario/flow-go.svg)](https://pkg.go.dev/github.com/acidobinario/flow-go)
[![CI](https://github.com/acidobinario/flow-go/actions/workflows/ci.yml/badge.svg)](https://github.com/acidobinario/flow-go/actions/workflows/ci.yml)

A Go client for [Flow](https://www.flow.cl), the Chilean payment gateway.

- **All of the API**: payments, refunds, customers, cards and charges, plans, subscriptions, additional items, coupons, invoices, settlements and merchants: 69 endpoints
- Requests signed with HMAC-SHA256, and required parameters checked before anything is sent
- `http.Handler`s for the confirmation and refund callbacks
- Copes with Flow's loosely typed responses (numbers as strings, flags as `0`/`1`, `optional` as an object or as text)
- An iterator for any list: `for x, err := range flow.All(...)`
- Standard library only, no dependencies; 100% test coverage, fuzzed decoders

Flow did not make this library and does not endorse it.

## Install

```sh
go get github.com/acidobinario/flow-go
```

Requires Go 1.26 or later. The package name is `flow`.

## Client

```go
import flow "github.com/acidobinario/flow-go"

client, err := flow.NewClient(apiKey, secretKey)                     // production
client, err := flow.NewClient(apiKey, secretKey, flow.WithSandbox()) // sandbox
```

The keys are in your Flow account under **Mis datos**. Sandbox and production keys are different, and each set only works on its own environment. Keep the secret key out of your code: read it from the environment or a secret manager.

| Option | Default |
|---|---|
| `WithSandbox()` | production, `https://www.flow.cl/api` |
| `WithBaseURL(url)` | for a proxy or a test server |
| `WithHTTPClient(hc)` | `http.Client` with a 30 s timeout |

Endpoints are grouped into services the way Flow's reference groups them: `client.Payments`, `client.Refunds`, `client.Customers`, `client.Plans`, `client.Subscriptions`, `client.SubscriptionItems`, `client.Coupons`, `client.Invoices`, `client.Settlements`, `client.Merchants`. Every method takes a `context.Context`, and the client is safe for concurrent use.

## Taking a payment

```go
order, err := client.Payments.Create(ctx, flow.CreatePaymentRequest{
	CommerceOrder:   "ORDER-1001",              // your ID; Flow rejects a repeated one
	Subject:         "Order #1001",
	Amount:          11990,                     // CLP has no decimals
	Email:           "payer@example.com",
	URLConfirmation: "https://shop.example/flow/confirm",
	URLReturn:       "https://shop.example/flow/return",
	Timeout:         48 * time.Hour,            // optional: the order expires
	Optional:        map[string]string{"rut": "11111111-1"},
})
if err != nil {
	return err
}
http.Redirect(w, r, order.RedirectURL(), http.StatusSeeOther)
```

`client.Payments.CreateEmail` creates the same order and has Flow email the payment link to the payer.

### Confirmation (`urlConfirmation`)

When the payment settles, Flow POSTs a `token` to `urlConfirmation`. Mark orders as paid there and not on the return page: the payer may close the browser before getting back, and cash payments settle hours later.

```go
mux.Handle("POST /flow/confirm", flow.ConfirmationHandler(client,
	func(ctx context.Context, p *flow.Payment) error {
		if p.Status != flow.PaymentPaid {
			return nil
		}
		order, err := db.OrderByCommerceID(ctx, p.CommerceOrder)
		if err != nil {
			return err
		}
		if float64(p.Amount) != order.Total {
			return fmt.Errorf("order %s: paid %v, expected %v", p.CommerceOrder, p.Amount, order.Total)
		}
		return db.MarkPaid(ctx, order.ID) // must be idempotent: Flow may confirm twice
	}))
```

The handler asks Flow for the payment using the token. Callbacks are **not signed**, so the token is all the request is trusted for. The handler answers 200 when your function returns `nil`. It answers 500 when Flow or your function fails, and Flow then emails the account an integration alert. Flow waits at most 15 seconds, so do slow work (emails) after answering.

### Return page (`urlReturn`)

```go
mux.HandleFunc("POST /flow/return", func(w http.ResponseWriter, r *http.Request) {
	token, err := flow.TokenFromRequest(r)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	p, err := client.Payments.Status(r.Context(), token)
	// ...
	switch p.Status {
	case flow.PaymentPaid:                            // thank you
	case flow.PaymentPending:                         // cash and other slow methods
	case flow.PaymentRejected, flow.PaymentCanceled: // let them retry
	}
})
```

### Looking payments up

```go
p, err := client.Payments.Status(ctx, token)
p, err := client.Payments.StatusByCommerceOrder(ctx, "ORDER-1001")
p, err := client.Payments.StatusByFlowOrder(ctx, 8765456)
p, err := client.Payments.StatusExtended(ctx, token) // + card data and p.LastError

for p, err := range flow.All(ctx, client.Payments.List, flow.PaymentListOptions{Date: day}) {
	if err != nil {
		return err
	}
	fmt.Println(p.CommerceOrder, p.Amount, p.PaymentData.Fee)
}
```

## Refunds

```go
ref, err := client.Refunds.Create(ctx, flow.CreateRefundRequest{
	RefundCommerceOrder: "REFUND-1001",
	ReceiverEmail:       "payer@example.com",
	Amount:              11990,
	URLCallback:         "https://shop.example/flow/refund",
	CommerceTrxID:       "ORDER-1001", // or FlowTrxID: the payment's flowOrder
})

mux.Handle("POST /flow/refund", flow.RefundCallbackHandler(client,
	func(ctx context.Context, r *flow.Refund) error {
		return db.SetRefundStatus(ctx, r.Token, r.Status) // created, accepted, rejected, refunded, canceled
	}))
```

## Customers, cards and subscriptions

```go
customer, err := client.Customers.Create(ctx, flow.CreateCustomerRequest{
	Name: "Ana Pérez", Email: "ana@example.com", ExternalID: "user-42",
})

// Card registration: send the customer to reg.RedirectURL(); Flow POSTs a
// token to urlReturn, and RegisterStatus turns it into the result.
reg, err := client.Customers.Register(ctx, customer.CustomerID, "https://shop.example/flow/card")
res, err := client.Customers.RegisterStatus(ctx, token)

// Charge the registered card, or issue a payment link when there is none.
col, err := client.Customers.Collect(ctx, flow.CollectRequest{ /* ... */ })

plan, err := client.Plans.Create(ctx, flow.PlanRequest{
	PlanID: "monthly-lab", Name: "Lab monthly", Amount: 9990, Interval: flow.Monthly,
})
sub, err := client.Subscriptions.Create(ctx, flow.CreateSubscriptionRequest{
	PlanID:          plan.PlanID,
	CustomerID:      customer.CustomerID,
	TrialPeriodDays: new(14),
})
```

Optional parameters where `0` is meaningful, such as trial days or a status filter, are pointers, and `nil` leaves them out. With Go 1.26 you can write the value inline as `new(0)`.

## Lists

Every list method returns one `*flow.Page[T]` (`Total`, `HasMore`, `Data`). `flow.All` walks all the pages of any of them, 100 records per request:

```go
for sub, err := range flow.All(ctx, client.Subscriptions.List, flow.SubscriptionListOptions{PlanID: "monthly-lab"}) {
	if err != nil {
		return err
	}
	// ...
}
```

## Errors

A request Flow refuses returns an `*flow.APIError`:

```go
if apiErr, ok := errors.AsType[*flow.APIError](err); ok {
	log.Printf("Flow answered %d (code %d): %s", apiErr.HTTPStatus, apiErr.Code, apiErr.Message)
}
```

Flow answers 400 for API errors (bad parameters, bad signature) and 401 for business errors (unknown token, duplicate order). A missing required parameter fails before the request is sent. Errors never include the API key or signature, even for GET requests, where they travel in the URL.

## Testing your integration

- Use `flow.WithSandbox()` and your sandbox keys. Flow lists test cards in its [docs](https://developers.flow.cl/docs/intro).
- For unit tests, point the client at an `httptest.Server` with `flow.WithBaseURL(srv.URL)`. `flow.Sign(params, secret)` lets a fake server check signatures the way Flow does.
- `urlConfirmation` must be reachable from the internet. While developing, use a tunnel such as cloudflared or ngrok.

## Coverage

| Group | Endpoints | Service |
|---|---|---|
| payment | create, createEmail, getStatus, getStatusExtended, getStatusByCommerceId, getStatusByFlowOrder, getStatusByFlowOrderExtended, getPayments, getTransactions | `Payments` |
| refund | create, cancel, getStatus | `Refunds` |
| customer | create, edit, delete, get, list, register, getRegisterStatus, unRegister, charge, collect, batchCollect, getBatchCollectStatus, reverseCharge, getCharges, getChargeAttemps, getSubscriptions | `Customers` |
| plans | create, get, edit, delete, list | `Plans` |
| subscription | create, get, list, changeTrial, update, cancel, addCoupon, deleteCoupon, addItem, updateItem, deleteItem, changePlan, changePlanPreview, changePlanCancel | `Subscriptions` |
| subscription_item | create, get, edit, delete, list | `SubscriptionItems` |
| coupon | create, edit, delete, get, list | `Coupons` |
| invoice | get, cancel, outsidePayment, getOverDue, retryToCollect | `Invoices` |
| settlement | getByDate, getById, search, getByIdv2 | `Settlements` |
| merchant | create, edit, delete, get, list | `Merchants` |

Mapped from Flow's OpenAPI specification. Flow's docs do not say how array parameters are sent (`batchRows`, `planAdditionalList`), so this client sends them as JSON. Check them in the sandbox before relying on them.

## Security

See [SECURITY.md](SECURITY.md) to report a vulnerability.

## License

[MIT](LICENSE)

The Go gopher was designed by [Renée French](https://reneefrench.blogspot.com/) and is
licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

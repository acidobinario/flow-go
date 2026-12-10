package flow_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	flow "github.com/acidobinario/flow-go"
)

func Example() {
	client, err := flow.NewClient(os.Getenv("FLOW_API_KEY"), os.Getenv("FLOW_SECRET_KEY"), flow.WithSandbox())
	if err != nil {
		log.Fatal(err)
	}

	// Checkout: create the payment order and send the payer to Flow.
	http.HandleFunc("POST /checkout", func(w http.ResponseWriter, r *http.Request) {
		order, err := client.Payments.Create(r.Context(), flow.CreatePaymentRequest{
			CommerceOrder:   "ORDER-1001",
			Subject:         "Order #1001",
			Amount:          11990,
			Email:           "payer@example.com",
			URLConfirmation: "https://shop.example/flow/confirm",
			URLReturn:       "https://shop.example/flow/return",
		})
		if err != nil {
			http.Error(w, "payment unavailable", http.StatusBadGateway)
			return
		}
		http.Redirect(w, r, order.RedirectURL(), http.StatusSeeOther)
	})

	// Server-to-server confirmation: where orders get marked as paid.
	http.Handle("POST /flow/confirm", flow.ConfirmationHandler(client, func(ctx context.Context, p *flow.Payment) error {
		if p.Status != flow.PaymentPaid {
			return nil
		}
		// Look up p.CommerceOrder, check p.Amount against it, and mark it
		// paid once: Flow may confirm more than once.
		return nil
	}))

	// The payer's browser comes back here.
	http.HandleFunc("POST /flow/return", func(w http.ResponseWriter, r *http.Request) {
		token, err := flow.TokenFromRequest(r)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		p, err := client.Payments.Status(r.Context(), token)
		if err != nil {
			http.Error(w, "try again later", http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, "Your payment is %s", p.Status)
	})
}

func ExampleAll() {
	client, _ := flow.NewClient("api-key", "secret-key")
	ctx := context.Background()
	yesterday := time.Now().AddDate(0, 0, -1)

	for p, err := range flow.All(ctx, client.Payments.List, flow.PaymentListOptions{Date: yesterday}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(p.CommerceOrder, p.Amount)
	}
}

func ExampleAPIError() {
	client, _ := flow.NewClient("api-key", "secret-key")
	_, err := client.Payments.Status(context.Background(), "token")
	if apiErr, ok := errors.AsType[*flow.APIError](err); ok {
		log.Printf("Flow answered %d (code %d): %s", apiErr.HTTPStatus, apiErr.Code, apiErr.Message)
	}
}

func ExampleRefundService_Create() {
	client, _ := flow.NewClient("api-key", "secret-key")
	refund, err := client.Refunds.Create(context.Background(), flow.CreateRefundRequest{
		RefundCommerceOrder: "REFUND-1001",
		ReceiverEmail:       "payer@example.com",
		Amount:              11990,
		URLCallback:         "https://shop.example/flow/refund",
		CommerceTrxID:       "ORDER-1001",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(refund.Status)
}

func ExampleSubscriptionService_Create() {
	client, _ := flow.NewClient("api-key", "secret-key")
	ctx := context.Background()

	plan, err := client.Plans.Create(ctx, flow.PlanRequest{
		PlanID: "monthly-lab", Name: "Lab monthly", Amount: 9990, Interval: flow.Monthly,
	})
	if err != nil {
		log.Fatal(err)
	}
	customer, err := client.Customers.Create(ctx, flow.CreateCustomerRequest{
		Name: "Ana Pérez", Email: "ana@example.com", ExternalID: "user-42",
	})
	if err != nil {
		log.Fatal(err)
	}
	sub, err := client.Subscriptions.Create(ctx, flow.CreateSubscriptionRequest{
		PlanID: plan.PlanID, CustomerID: customer.CustomerID,
		TrialPeriodDays: new(14), // Go 1.26: new with a value
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sub.SubscriptionID, sub.Status)
}

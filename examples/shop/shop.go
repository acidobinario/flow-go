// Package shop holds what every example shares: the Flow client, a pretend
// order store and the business logic. Only the routing changes from one
// example to the next.
package shop

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	flow "github.com/acidobinario/flow-go"
)

// Form is the page that starts a payment.
const Form = `<!doctype html>
<meta charset="utf-8">
<title>flow-go</title>
<form method="post" action="/pagar">
  <input type="email" name="email" placeholder="tu@correo.cl" required>
  <button>Pagar $1.000</button>
</form>`

// Client builds a sandbox client from FLOW_API_KEY and FLOW_SECRET_KEY.
func Client() *flow.Client {
	c, err := flow.NewClient(os.Getenv("FLOW_API_KEY"), os.Getenv("FLOW_SECRET_KEY"), flow.WithSandbox())
	if err != nil {
		log.Fatal(err)
	}
	return c
}

// Addr is the address to listen on: PORT, or 8080.
func Addr() string {
	if p := os.Getenv("PORT"); p != "" {
		return ":" + p
	}
	return ":8080"
}

// orders maps each commerce order to its amount. A real shop uses its database.
var orders sync.Map

// NewPayment registers an order and returns the request that pays for it.
// BASE_URL must be reachable by Flow, for example a cloudflared tunnel.
func NewPayment(email string) flow.CreatePaymentRequest {
	id := strconv.FormatInt(time.Now().UnixNano(), 10)
	const amount = 1000
	orders.Store(id, flow.Amount(amount))
	base := os.Getenv("BASE_URL")
	return flow.CreatePaymentRequest{
		CommerceOrder:   id,
		Subject:         "Pedido " + id,
		Amount:          amount,
		Email:           email,
		URLConfirmation: base + "/flow/confirmar",
		URLReturn:       base + "/flow/retorno",
	}
}

// Confirm is the business logic behind urlConfirmation. It must be idempotent:
// Flow may confirm the same payment twice.
func Confirm(_ context.Context, p *flow.Payment) error {
	if p.Status != flow.PaymentPaid {
		return nil
	}
	want, ok := orders.Load(p.CommerceOrder)
	if !ok {
		return fmt.Errorf("pedido %s desconocido", p.CommerceOrder)
	}
	if p.Amount != want {
		return fmt.Errorf("pedido %s: pagó %v, se esperaba %v", p.CommerceOrder, p.Amount, want)
	}
	log.Printf("pedido %s pagado", p.CommerceOrder)
	return nil
}

// ReturnMessage is what the payer reads back on the shop after paying.
func ReturnMessage(p *flow.Payment) string {
	switch p.Status {
	case flow.PaymentPaid:
		return "¡Gracias! Tu pago está confirmado."
	case flow.PaymentPending:
		return "Tu pago está pendiente. Te avisaremos cuando se confirme."
	default:
		return "El pago no se completó. Puedes intentarlo de nuevo."
	}
}

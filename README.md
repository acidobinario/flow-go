<p align="center">
  <img src="assets/logo.png" alt="El gopher de Go asomándose sobre la palabra flow" width="280">
</p>

# flow-go

[![Go Reference](https://pkg.go.dev/badge/github.com/acidobinario/flow-go.svg)](https://pkg.go.dev/github.com/acidobinario/flow-go)
[![CI](https://github.com/acidobinario/flow-go/actions/workflows/ci.yml/badge.svg)](https://github.com/acidobinario/flow-go/actions/workflows/ci.yml)

Cliente en Go para [Flow](https://www.flow.cl), la pasarela de pagos chilena.

- **Toda la API**: pagos, reembolsos, clientes, tarjetas y cargos, planes, suscripciones, ítems adicionales, cupones, boletas, liquidaciones y comercios asociados: 69 endpoints
- Cada request va firmado con HMAC-SHA256, y los parámetros obligatorios se revisan antes de enviar nada
- `http.Handler`s listos para los callbacks de confirmación y de reembolso
- Tolera las respuestas de tipado laxo de Flow (números como texto, flags como `0`/`1`, `optional` como objeto o como texto)
- Un iterador para cualquier listado: `for x, err := range flow.All(...)`
- Solo biblioteca estándar, sin dependencias; 100% de cobertura de tests y decodificadores con fuzzing

Esta biblioteca no es de Flow ni cuenta con su respaldo.

## Instalación

```sh
go get github.com/acidobinario/flow-go
```

Requiere Go 1.26 o superior. El paquete se llama `flow`.

## Cliente

```go
import flow "github.com/acidobinario/flow-go"

client, err := flow.NewClient(apiKey, secretKey)                     // producción
client, err := flow.NewClient(apiKey, secretKey, flow.WithSandbox()) // sandbox
```

Las llaves están en tu cuenta de Flow, en **Mis datos**. Las de sandbox y las de producción son distintas, y cada par funciona solo en su ambiente. No dejes la secret key en el código: léela desde una variable de entorno o un gestor de secretos.

| Opción | Por defecto |
|---|---|
| `WithSandbox()` | producción, `https://www.flow.cl/api` |
| `WithBaseURL(url)` | para un proxy o un servidor de pruebas |
| `WithHTTPClient(hc)` | `http.Client` con timeout de 30 s |

Los endpoints se agrupan en servicios igual que en la referencia de Flow: `client.Payments`, `client.Refunds`, `client.Customers`, `client.Plans`, `client.Subscriptions`, `client.SubscriptionItems`, `client.Coupons`, `client.Invoices`, `client.Settlements`, `client.Merchants`. Todos los métodos reciben un `context.Context`, y el cliente se puede usar desde varias goroutines a la vez.

## Cobrar un pago

```go
order, err := client.Payments.Create(ctx, flow.CreatePaymentRequest{
	CommerceOrder:   "PEDIDO-1001",             // tu ID; Flow rechaza uno repetido
	Subject:         "Pedido #1001",
	Amount:          11990,                     // el CLP no tiene decimales
	Email:           "cliente@example.com",
	URLConfirmation: "https://tienda.example/flow/confirmar",
	URLReturn:       "https://tienda.example/flow/retorno",
	Timeout:         48 * time.Hour,            // opcional: la orden vence
	Optional:        map[string]string{"rut": "11111111-1"},
})
if err != nil {
	return err
}
http.Redirect(w, r, order.RedirectURL(), http.StatusSeeOther)
```

`client.Payments.CreateEmail` crea la misma orden y hace que Flow le mande el link de pago por correo a quien paga.

### Confirmación (`urlConfirmation`)

Cuando el pago se concreta, Flow hace un POST con un `token` a `urlConfirmation`. Marca los pedidos como pagados ahí y no en la página de retorno: quien paga puede cerrar el navegador antes de volver, y los pagos en efectivo se concretan horas después.

```go
mux.Handle("POST /flow/confirmar", flow.ConfirmationHandler(client,
	func(ctx context.Context, p *flow.Payment) error {
		if p.Status != flow.PaymentPaid {
			return nil
		}
		order, err := db.OrderByCommerceID(ctx, p.CommerceOrder)
		if err != nil {
			return err
		}
		if float64(p.Amount) != order.Total {
			return fmt.Errorf("pedido %s: pagó %v, se esperaba %v", p.CommerceOrder, p.Amount, order.Total)
		}
		return db.MarkPaid(ctx, order.ID) // tiene que ser idempotente: Flow puede confirmar dos veces
	}))
```

El handler le pide el pago a Flow usando el token. Los callbacks **no vienen firmados**, así que del request solo se confía en el token. El handler responde 200 cuando tu función devuelve `nil`, y 500 cuando falla Flow o tu función; en ese caso Flow le manda a la cuenta un correo de alerta de integración. Flow espera 15 segundos como máximo, así que deja lo lento (correos) para después de responder.

### Página de retorno (`urlReturn`)

```go
mux.HandleFunc("POST /flow/retorno", func(w http.ResponseWriter, r *http.Request) {
	token, err := flow.TokenFromRequest(r)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	p, err := client.Payments.Status(r.Context(), token)
	// ...
	switch p.Status {
	case flow.PaymentPaid:                            // gracias por tu compra
	case flow.PaymentPending:                         // efectivo y otros medios lentos
	case flow.PaymentRejected, flow.PaymentCanceled: // ofrécele reintentar
	}
})
```

### Consultar pagos

```go
p, err := client.Payments.Status(ctx, token)
p, err := client.Payments.StatusByCommerceOrder(ctx, "PEDIDO-1001")
p, err := client.Payments.StatusByFlowOrder(ctx, 8765456)
p, err := client.Payments.StatusExtended(ctx, token) // + datos de la tarjeta y p.LastError

for p, err := range flow.All(ctx, client.Payments.List, flow.PaymentListOptions{Date: day}) {
	if err != nil {
		return err
	}
	fmt.Println(p.CommerceOrder, p.Amount, p.PaymentData.Fee)
}
```

## Reembolsos

```go
ref, err := client.Refunds.Create(ctx, flow.CreateRefundRequest{
	RefundCommerceOrder: "REEMBOLSO-1001",
	ReceiverEmail:       "cliente@example.com",
	Amount:              11990,
	URLCallback:         "https://tienda.example/flow/reembolso",
	CommerceTrxID:       "PEDIDO-1001", // o FlowTrxID: el flowOrder del pago
})

mux.Handle("POST /flow/reembolso", flow.RefundCallbackHandler(client,
	func(ctx context.Context, r *flow.Refund) error {
		return db.SetRefundStatus(ctx, r.Token, r.Status) // created, accepted, rejected, refunded, canceled
	}))
```

## Clientes, tarjetas y suscripciones

```go
customer, err := client.Customers.Create(ctx, flow.CreateCustomerRequest{
	Name: "Ana Pérez", Email: "ana@example.com", ExternalID: "user-42",
})

// Registro de tarjeta: manda al cliente a reg.RedirectURL(); Flow hace un POST
// con un token a urlReturn, y RegisterStatus lo convierte en el resultado.
reg, err := client.Customers.Register(ctx, customer.CustomerID, "https://tienda.example/flow/tarjeta")
res, err := client.Customers.RegisterStatus(ctx, token)

// Cobra a la tarjeta registrada, o genera un link de pago si no tiene una.
col, err := client.Customers.Collect(ctx, flow.CollectRequest{ /* ... */ })

plan, err := client.Plans.Create(ctx, flow.PlanRequest{
	PlanID: "lab-mensual", Name: "Lab mensual", Amount: 9990, Interval: flow.Monthly,
})
sub, err := client.Subscriptions.Create(ctx, flow.CreateSubscriptionRequest{
	PlanID:          plan.PlanID,
	CustomerID:      customer.CustomerID,
	TrialPeriodDays: new(14),
})
```

Los parámetros opcionales donde el `0` significa algo, como los días de prueba o un filtro por estado, son punteros, y `nil` los deja fuera. Desde Go 1.26 puedes escribir el valor en la misma línea con `new(0)`.

## Listados

Cada método de listado devuelve una `*flow.Page[T]` (`Total`, `HasMore`, `Data`). `flow.All` recorre todas las páginas de cualquiera de ellos, de a 100 registros por request:

```go
for sub, err := range flow.All(ctx, client.Subscriptions.List, flow.SubscriptionListOptions{PlanID: "lab-mensual"}) {
	if err != nil {
		return err
	}
	// ...
}
```

## Errores

Un request que Flow rechaza devuelve un `*flow.APIError`:

```go
if apiErr, ok := errors.AsType[*flow.APIError](err); ok {
	log.Printf("Flow respondió %d (código %d): %s", apiErr.HTTPStatus, apiErr.Code, apiErr.Message)
}
```

Flow responde 400 a los errores de API (parámetros malos, firma inválida) y 401 a los de negocio (token desconocido, orden duplicada). Si falta un parámetro obligatorio, el error sale antes de enviar el request. Los errores nunca incluyen la API key ni la firma, ni siquiera en los GET, donde viajan en la URL.

## Usar con tu router

`flow.ConfirmationHandler` y `flow.RefundCallbackHandler` son `http.Handler`, y `flow.TokenFromRequest` recibe un `*http.Request`, así que funcionan con cualquier router:

| Router | Callback de Flow | Token en tu propio handler |
|---|---|---|
| `net/http` | `mux.Handle("POST /flow/confirmar", h)` | `flow.TokenFromRequest(r)` |
| [chi](https://github.com/go-chi/chi) | `r.Method(http.MethodPost, "/flow/confirmar", h)` | `flow.TokenFromRequest(r)` |
| [gorilla/mux](https://github.com/gorilla/mux) | `r.Handle("/flow/confirmar", h).Methods(http.MethodPost)` | `flow.TokenFromRequest(r)` |
| [gin](https://github.com/gin-gonic/gin) | `r.POST("/flow/confirmar", gin.WrapH(h))` | `flow.TokenFromRequest(c.Request)` |
| [echo](https://github.com/labstack/echo) | `e.POST("/flow/confirmar", echo.WrapHandler(h))` | `flow.TokenFromRequest(c.Request())` |
| [fiber](https://github.com/gofiber/fiber) | `app.Post("/flow/confirmar", adaptor.HTTPHandler(h))` | usa `c.FormValue("token")` |

Fiber no usa `net/http` sino fasthttp, por eso necesita el `adaptor` que trae el mismo fiber.

En [`examples/`](examples) hay una tienda mínima por router (formulario de pago, confirmación y página de retorno) lista para correr contra el sandbox:

```sh
cd examples
FLOW_API_KEY=… FLOW_SECRET_KEY=… BASE_URL=https://tu-tunel.example go run ./gin
```

`BASE_URL` es la URL pública por la que Flow llega a tu máquina, y `PORT` cambia el puerto (8080 por defecto). Los ejemplos son un módulo aparte: gin, chi y compañía no entran a las dependencias de la biblioteca.

## Probar tu integración

- Usa `flow.WithSandbox()` con tus llaves de sandbox. Flow publica tarjetas de prueba en su [documentación](https://developers.flow.cl/docs/intro).
- Para tests unitarios, apunta el cliente a un `httptest.Server` con `flow.WithBaseURL(srv.URL)`. Con `flow.Sign(params, secret)` un servidor falso puede verificar firmas igual que Flow.
- `urlConfirmation` tiene que ser accesible desde internet. Mientras desarrollas, usa un túnel como cloudflared o ngrok.

## Cobertura de la API

| Grupo | Endpoints | Servicio |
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

Mapeado desde la especificación OpenAPI de Flow. La documentación de Flow no dice cómo se envían los parámetros de tipo arreglo (`batchRows`, `planAdditionalList`), así que este cliente los manda como JSON. Pruébalos en sandbox antes de depender de ellos.

## Seguridad

Para reportar una vulnerabilidad, revisa [SECURITY.md](SECURITY.md).

## Licencia

[MIT](LICENSE)

El gopher de Go fue diseñado por [Renée French](https://reneefrench.blogspot.com/) y
está licenciado bajo [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

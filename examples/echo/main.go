// Command echo uses flow-go with github.com/labstack/echo/v5.
package main

import (
	"log"
	"net/http"

	flow "github.com/acidobinario/flow-go"
	"github.com/acidobinario/flow-go/examples/shop"
	"github.com/labstack/echo/v5"
)

func main() {
	client := shop.Client()
	e := echo.New()

	e.GET("/", func(c *echo.Context) error {
		return c.HTML(http.StatusOK, shop.Form)
	})

	e.POST("/pagar", func(c *echo.Context) error {
		order, err := client.Payments.Create(c.Request().Context(), shop.NewPayment(c.FormValue("email")))
		if err != nil {
			log.Print(err)
			return c.String(http.StatusBadGateway, "no se pudo crear el pago")
		}
		return c.Redirect(http.StatusSeeOther, order.RedirectURL())
	})

	// echo.WrapHandler turns any http.Handler into an echo handler.
	e.POST("/flow/confirmar", echo.WrapHandler(flow.ConfirmationHandler(client, shop.Confirm)))

	e.POST("/flow/retorno", func(c *echo.Context) error {
		token, err := flow.TokenFromRequest(c.Request()) // the *http.Request underneath
		if err != nil {
			return c.String(http.StatusBadRequest, "falta el token")
		}
		p, err := client.Payments.Status(c.Request().Context(), token)
		if err != nil {
			log.Print(err)
			return c.String(http.StatusBadGateway, "no se pudo consultar el pago")
		}
		return c.String(http.StatusOK, shop.ReturnMessage(p))
	})

	log.Fatal(e.Start(shop.Addr()))
}

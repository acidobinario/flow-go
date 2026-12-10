// Command gin uses flow-go with github.com/gin-gonic/gin.
package main

import (
	"log"
	"net/http"

	flow "github.com/acidobinario/flow-go"
	"github.com/acidobinario/flow-go/examples/shop"
	"github.com/gin-gonic/gin"
)

func main() {
	client := shop.Client()
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(shop.Form))
	})

	r.POST("/pagar", func(c *gin.Context) {
		order, err := client.Payments.Create(c.Request.Context(), shop.NewPayment(c.PostForm("email")))
		if err != nil {
			log.Print(err)
			c.String(http.StatusBadGateway, "no se pudo crear el pago")
			return
		}
		c.Redirect(http.StatusSeeOther, order.RedirectURL())
	})

	// gin.WrapH turns any http.Handler into a gin handler.
	r.POST("/flow/confirmar", gin.WrapH(flow.ConfirmationHandler(client, shop.Confirm)))

	r.POST("/flow/retorno", func(c *gin.Context) {
		token, err := flow.TokenFromRequest(c.Request) // the *http.Request underneath
		if err != nil {
			c.String(http.StatusBadRequest, "falta el token")
			return
		}
		p, err := client.Payments.Status(c.Request.Context(), token)
		if err != nil {
			log.Print(err)
			c.String(http.StatusBadGateway, "no se pudo consultar el pago")
			return
		}
		c.String(http.StatusOK, shop.ReturnMessage(p))
	})

	log.Fatal(r.Run(shop.Addr()))
}

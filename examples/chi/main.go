// Command chi uses flow-go with github.com/go-chi/chi.
package main

import (
	"log"
	"net/http"

	flow "github.com/acidobinario/flow-go"
	"github.com/acidobinario/flow-go/examples/shop"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	client := shop.Client()
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(shop.Form))
	})

	r.Post("/pagar", func(w http.ResponseWriter, r *http.Request) {
		order, err := client.Payments.Create(r.Context(), shop.NewPayment(r.FormValue("email")))
		if err != nil {
			log.Print(err)
			http.Error(w, "no se pudo crear el pago", http.StatusBadGateway)
			return
		}
		http.Redirect(w, r, order.RedirectURL(), http.StatusSeeOther)
	})

	// chi takes any http.Handler.
	r.Method(http.MethodPost, "/flow/confirmar", flow.ConfirmationHandler(client, shop.Confirm))

	r.Post("/flow/retorno", func(w http.ResponseWriter, r *http.Request) {
		token, err := flow.TokenFromRequest(r)
		if err != nil {
			http.Error(w, "falta el token", http.StatusBadRequest)
			return
		}
		p, err := client.Payments.Status(r.Context(), token)
		if err != nil {
			log.Print(err)
			http.Error(w, "no se pudo consultar el pago", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(shop.ReturnMessage(p)))
	})

	log.Fatal(http.ListenAndServe(shop.Addr(), r))
}

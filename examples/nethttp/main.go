// Command nethttp uses flow-go with the standard library's http.ServeMux.
package main

import (
	"log"
	"net/http"

	flow "github.com/acidobinario/flow-go"
	"github.com/acidobinario/flow-go/examples/shop"
)

func main() {
	client := shop.Client()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(shop.Form))
	})

	mux.HandleFunc("POST /pagar", func(w http.ResponseWriter, r *http.Request) {
		order, err := client.Payments.Create(r.Context(), shop.NewPayment(r.FormValue("email")))
		if err != nil {
			log.Print(err)
			http.Error(w, "no se pudo crear el pago", http.StatusBadGateway)
			return
		}
		http.Redirect(w, r, order.RedirectURL(), http.StatusSeeOther)
	})

	// flow.ConfirmationHandler is an http.Handler: mount it as is.
	mux.Handle("POST /flow/confirmar", flow.ConfirmationHandler(client, shop.Confirm))

	mux.HandleFunc("POST /flow/retorno", func(w http.ResponseWriter, r *http.Request) {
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

	log.Fatal(http.ListenAndServe(shop.Addr(), mux))
}

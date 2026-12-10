// Command gorilla uses flow-go with github.com/gorilla/mux.
package main

import (
	"log"
	"net/http"

	flow "github.com/acidobinario/flow-go"
	"github.com/acidobinario/flow-go/examples/shop"
	"github.com/gorilla/mux"
)

func main() {
	client := shop.Client()
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(shop.Form))
	}).Methods(http.MethodGet)

	r.HandleFunc("/pagar", func(w http.ResponseWriter, r *http.Request) {
		order, err := client.Payments.Create(r.Context(), shop.NewPayment(r.FormValue("email")))
		if err != nil {
			log.Print(err)
			http.Error(w, "no se pudo crear el pago", http.StatusBadGateway)
			return
		}
		http.Redirect(w, r, order.RedirectURL(), http.StatusSeeOther)
	}).Methods(http.MethodPost)

	// gorilla/mux takes any http.Handler.
	r.Handle("/flow/confirmar", flow.ConfirmationHandler(client, shop.Confirm)).Methods(http.MethodPost)

	r.HandleFunc("/flow/retorno", func(w http.ResponseWriter, r *http.Request) {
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
	}).Methods(http.MethodPost)

	log.Fatal(http.ListenAndServe(shop.Addr(), r))
}

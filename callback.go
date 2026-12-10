package flow

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
)

// maxCallbackBytes caps the body read from a Flow callback, which only
// carries a token.
const maxCallbackBytes = 64 << 10

// TokenFromRequest returns the token Flow posts to urlConfirmation,
// urlReturn, url_return and the urlCallBack of refunds and batch collects.
// A "token" query parameter is accepted too.
//
// The token is only an identifier. Callbacks are not signed, so trust
// nothing else in the request: ask Flow for the status with the token.
func TokenFromRequest(r *http.Request) (string, error) {
	if r.Body != nil {
		r.Body = http.MaxBytesReader(nil, r.Body, maxCallbackBytes)
	}
	if err := r.ParseForm(); err != nil {
		return "", err
	}
	token := r.Form.Get("token")
	if token == "" {
		return "", errors.New("flow: request has no token")
	}
	return token, nil
}

// ConfirmationHandler returns the handler for urlConfirmation. It reads the
// token, fetches the payment from Flow and passes it to fn.
//
// Flow can confirm more than once, and before or after the payer is back on
// urlReturn, so fn must be idempotent. Check [Payment.Status] and compare
// [Payment.Amount] with your order before fulfilling it.
//
// The handler answers 200 when fn returns nil. When Flow or fn fails it logs
// the error with [slog] and answers 500, which makes Flow email the account
// an integration alert. Flow waits at most 15 seconds for the answer.
func ConfirmationHandler(c *Client, fn func(context.Context, *Payment) error) http.Handler {
	return callbackHandler(c.Payments.Status, fn)
}

// RefundCallbackHandler returns the handler for a refund's URLCallback. It
// reads the token, fetches the refund from Flow and passes it to fn, which
// must be idempotent. It answers like [ConfirmationHandler].
func RefundCallbackHandler(c *Client, fn func(context.Context, *Refund) error) http.Handler {
	return callbackHandler(c.Refunds.Status, fn)
}

func callbackHandler[T any](fetch func(context.Context, string) (*T, error), fn func(context.Context, *T) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := TokenFromRequest(r)
		if err != nil {
			http.Error(w, "missing token", http.StatusBadRequest)
			return
		}
		v, err := fetch(r.Context(), token)
		if err == nil {
			err = fn(r.Context(), v)
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "flow: callback failed", "path", r.URL.Path, "error", err)
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

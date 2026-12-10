package flow

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postForm(body string) *http.Request {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/flow/callback", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func TestTokenFromRequest(t *testing.T) {
	if tok, err := TokenFromRequest(postForm("token=ABC")); err != nil || tok != "ABC" {
		t.Errorf("form: %q, %v", tok, err)
	}
	r := &http.Request{Method: http.MethodGet, URL: &url.URL{RawQuery: "token=Q"}}
	if tok, err := TokenFromRequest(r); err != nil || tok != "Q" {
		t.Errorf("query without body: %q, %v", tok, err)
	}
	if _, err := TokenFromRequest(postForm("other=1")); err == nil {
		t.Error("no token: want error")
	}
	huge := "token=" + strings.Repeat("a", maxCallbackBytes)
	if _, err := TokenFromRequest(postForm(huge)); err == nil {
		t.Error("oversized body: want error")
	}
}

func TestCallbackHandlers(t *testing.T) {
	c, got := fakeFlow(t, http.StatusOK, `{"token":"T","commerceOrder":"ORD-1","status":2}`)
	var payment *Payment
	var refund *Refund
	var fail error
	confirm := ConfirmationHandler(c, func(_ context.Context, p *Payment) error { payment = p; return fail })
	rc, rgot := fakeFlow(t, http.StatusOK, `{"token":"T","status":"refunded"}`)
	refunds := RefundCallbackHandler(rc, func(_ context.Context, r *Refund) error { refund = r; return fail })

	serve := func(h http.Handler, r *http.Request) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}

	if code := serve(confirm, postForm("token=T")); code != 200 || payment.Status != PaymentPaid {
		t.Fatalf("confirmation: %d, %+v", code, payment)
	}
	if code := serve(refunds, postForm("token=T")); code != 200 || refund.Status != RefundRefunded {
		t.Fatalf("refund: %d, %+v", code, refund)
	}
	if (*got)[0].path != "/payment/getStatus" || (*rgot)[0].path != "/refund/getStatus" {
		t.Fatalf("status lookups: %v, %v", (*got)[0].path, (*rgot)[0].path)
	}

	if code := serve(confirm, postForm("")); code != http.StatusBadRequest {
		t.Errorf("no token: %d", code)
	}
	fail = errors.New("db down")
	if code := serve(confirm, postForm("token=T")); code != http.StatusInternalServerError {
		t.Errorf("fn error: %d", code)
	}

	down, _ := fakeFlow(t, http.StatusInternalServerError, "")
	h := ConfirmationHandler(down, func(context.Context, *Payment) error { t.Fatal("fn called"); return nil })
	if code := serve(h, postForm("token=T")); code != http.StatusInternalServerError {
		t.Errorf("Flow error: %d", code)
	}
}

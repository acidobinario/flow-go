package flow

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSign(t *testing.T) {
	// The example from Flow's docs; the expected value was computed apart with
	// printf 'amount5000apiKeyXXXX-XXXX-XXXXcurrencyCLP' | openssl dgst -sha256 -hmac secret
	params := url.Values{
		"currency": {"CLP"},
		"apiKey":   {"XXXX-XXXX-XXXX"},
		"amount":   {"5000"},
		"s":        {"the signature itself is not signed"},
	}
	const want = "fe613067477f15cff28b4fdd1116e23343c4fe995f9072f4d87014aba1ac7246"
	if got := Sign(params, "secret"); got != want {
		t.Fatalf("Sign = %s, want %s", got, want)
	}
}

func TestNewClient(t *testing.T) {
	if _, err := NewClient("", "secret"); err == nil {
		t.Error("empty apiKey: want error")
	}
	if _, err := NewClient("key", ""); err == nil {
		t.Error("empty secretKey: want error")
	}

	c, err := NewClient("key", "secret")
	if err != nil || c.baseURL != ProductionURL || c.httpClient.Timeout != 30*time.Second {
		t.Fatalf("defaults: %+v, %v", c, err)
	}
	hc := &http.Client{}
	c, _ = NewClient("key", "secret", WithSandbox(), WithHTTPClient(hc))
	if c.baseURL != SandboxURL || c.httpClient != hc {
		t.Fatalf("options not applied: %+v", c)
	}
	if c.Payments == nil || c.Merchants == nil {
		t.Fatal("services not wired")
	}
}

func TestAPIErrors(t *testing.T) {
	long := strings.Repeat("x", 600)
	cases := []struct {
		name, body          string
		status, code        int
		wantMsg, wantString string
	}{
		{"flow error", `{"code":105,"message":"No services available"}`, 401, 105,
			"No services available", "flow: /payment/getStatus: 401 No services available (code 105)"},
		{"string code", `{"code":"7","message":"bad"}`, 400, 7, "bad", "flow: /payment/getStatus: 400 bad (code 7)"},
		{"plain text", "upstream exploded", 400, 0, "upstream exploded", "flow: /payment/getStatus: 400 upstream exploded"},
		{"empty body", "", 502, 0, "Bad Gateway", "flow: /payment/getStatus: 502 Bad Gateway"},
		{"long body", long, 500, 0, long[:512] + "…", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := fakeFlow(t, tc.status, tc.body)
			_, err := c.Payments.Status(t.Context(), "T")
			apiErr, ok := errors.AsType[*APIError](err)
			if !ok {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.HTTPStatus != tc.status || apiErr.Code != tc.code || apiErr.Message != tc.wantMsg {
				t.Errorf("got %+v", apiErr)
			}
			if tc.wantString != "" && err.Error() != tc.wantString {
				t.Errorf("Error() = %q, want %q", err.Error(), tc.wantString)
			}
		})
	}
}

func TestBadSignatureIsRejected(t *testing.T) {
	c, _ := fakeFlow(t, http.StatusOK, `{}`)
	c.secretKey = "wrong"
	_, err := c.Payments.Status(t.Context(), "T")
	if apiErr, ok := errors.AsType[*APIError](err); !ok || apiErr.Code != 108 {
		t.Fatalf("err = %v", err)
	}
}

func TestTransportErrors(t *testing.T) {
	ctx := t.Context()

	t.Run("bad base URL", func(t *testing.T) {
		c, _ := NewClient(testKey, "s", WithBaseURL("http://bad\x7f"))
		_, err := c.Payments.Status(ctx, "T")
		if err == nil || strings.Contains(err.Error(), testKey) {
			t.Fatalf("err = %v, want an error without the API key", err)
		}
	})

	t.Run("connection refused", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		srv.Close()
		c, _ := NewClient(testKey, "s", WithBaseURL(srv.URL))
		_, err := c.Payments.Status(ctx, "T")
		if err == nil || strings.Contains(err.Error(), testKey) {
			t.Fatalf("err = %v, want an error without the API key", err)
		}
	})

	t.Run("truncated body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			w.Write([]byte(`{"flowOrder":`))
			conn, _, _ := http.NewResponseController(w).Hijack()
			conn.(*net.TCPConn).Close()
		}))
		defer srv.Close()
		c, _ := NewClient("k", "s", WithBaseURL(srv.URL))
		if _, err := c.Payments.Status(ctx, "T"); err == nil {
			t.Fatal("want error")
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		c, _ := fakeFlow(t, http.StatusOK, `{"flowOrder":"not a number"}`)
		if _, err := c.Payments.Status(ctx, "T"); err == nil || !strings.Contains(err.Error(), "decoding response") {
			t.Fatalf("err = %v", err)
		}
	})
}

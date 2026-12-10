package flow

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

const (
	testKey    = "test-api-key"
	testSecret = "test-secret"
)

// request is what the fake Flow server received.
type request struct {
	method, path string
	params       url.Values
}

// fakeFlow starts a Flow API stand-in that answers every request with status
// and body, after rejecting badly signed ones as Flow does. It returns a
// client pointed at it and the requests it received.
func fakeFlow(t *testing.T, status int, body string) (*Client, *[]request) {
	t.Helper()
	var got []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		params := r.URL.Query()
		if r.Method == http.MethodPost {
			params = r.PostForm
			if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
				t.Errorf("POST Content-Type = %q", ct)
			}
		}
		got = append(got, request{r.Method, r.URL.Path, params})
		if params.Get("apiKey") != testKey || params.Get("s") != Sign(params, testSecret) {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"code":108,"message":"Invalid signature"}`)
			return
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(testKey, testSecret, WithBaseURL(srv.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}
	return c, &got
}

// sent returns the parameters of a request without apiKey and s.
func (r request) sent() map[string]string {
	m := map[string]string{}
	for k := range r.params {
		if k != "apiKey" && k != "s" {
			m[k] = r.params.Get(k)
		}
	}
	return m
}

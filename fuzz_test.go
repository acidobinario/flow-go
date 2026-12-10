package flow

import (
	"encoding/json"
	"net/url"
	"testing"
)

// FuzzDecode feeds arbitrary responses to the lenient decoders, which parse
// what the network sends: they may reject it, never panic.
func FuzzDecode(f *testing.F) {
	for _, seed := range []string{
		`{"flowOrder":1,"status":"2","amount":"12000.00","optional":"{\"a\":\"b\"}"}`,
		`{"total":"2","hasMore":1,"data":"[{\"flowOrder\":1}]"}`,
		`{"status":"1","cancel_at_period_end":"0","items":[{"amount":"5"}]}`,
		`null`, `""`, `[]`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(_ *testing.T, b []byte) {
		var p Payment
		_ = json.Unmarshal(b, &p)
		var page Page[Payment]
		_ = json.Unmarshal(b, &page)
		var s Subscription
		_ = json.Unmarshal(b, &s)
	})
}

// FuzzSign checks that signing is deterministic and ignores "s".
func FuzzSign(f *testing.F) {
	f.Add("amount", "5000", "secret")
	f.Fuzz(func(t *testing.T, k, v, secret string) {
		params := url.Values{k: {v}}
		got := Sign(params, secret)
		params.Set("s", "x")
		if k != "s" && Sign(params, secret) != got {
			t.Fatal("s must not change the signature")
		}
	})
}

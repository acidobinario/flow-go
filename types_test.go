package flow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
)

func TestAmount(t *testing.T) {
	for in, want := range map[string]Amount{
		`12000`: 12000, `"12000.00"`: 12000, `" 1.5 "`: 1.5, `-500`: -500, `""`: 0, `null`: 0,
	} {
		var a Amount
		if err := json.Unmarshal([]byte(in), &a); err != nil || a != want {
			t.Errorf("%s: got %v, %v; want %v", in, a, err, want)
		}
	}
	var a Amount
	if err := json.Unmarshal([]byte(`"abc"`), &a); err == nil {
		t.Error(`"abc": want error`)
	}
}

func TestBool(t *testing.T) {
	for in, want := range map[string]Bool{
		`true`: true, `1`: true, `"1"`: true, `false`: false, `0`: false, `"0"`: false, `null`: false,
	} {
		var b Bool
		if err := json.Unmarshal([]byte(in), &b); err != nil || b != want {
			t.Errorf("%s: got %v, %v", in, b, err)
		}
	}
}

func TestEnumsAcceptStrings(t *testing.T) {
	ptrs := []any{
		new(PaymentStatus), new(CustomerStatus), new(CollectType), new(Interval), new(PlanStatus),
		new(SubscriptionStatus), new(InvoiceStatus), new(MerchantStatus),
	}
	for _, p := range ptrs {
		for _, in := range []string{`2`, `"2"`} {
			if err := json.Unmarshal([]byte(in), p); err != nil || reflect.ValueOf(p).Elem().Int() != 2 {
				t.Errorf("%T from %s: %v", p, in, err)
			}
		}
		if err := json.Unmarshal([]byte(`"x"`), p); err == nil {
			t.Errorf("%T from \"x\": want error", p)
		}
	}
}

func TestPaymentStatusString(t *testing.T) {
	for s, want := range map[PaymentStatus]string{
		PaymentPending: "pending", PaymentPaid: "paid", PaymentRejected: "rejected",
		PaymentCancelled: "cancelled", 9: "PaymentStatus(9)",
	} {
		if s.String() != want {
			t.Errorf("%d: %q, want %q", int(s), s.String(), want)
		}
	}
}

func TestOptional(t *testing.T) {
	for in, want := range map[string]Optional{
		`{"rut":"1-9","n":2}`: {"rut": "1-9", "n": 2.0},
		`"{\"rut\":\"1-9\"}"`: {"rut": "1-9"},
		`""`:                  nil,
		`null`:                nil,
		`" "`:                 nil,
	} {
		var o Optional
		if err := json.Unmarshal([]byte(in), &o); err != nil || !reflect.DeepEqual(o, want) {
			t.Errorf("%s: got %v, %v; want %v", in, o, err, want)
		}
	}
	var o Optional
	if err := json.Unmarshal([]byte(`"not json"`), &o); err == nil {
		t.Error("want error")
	}
}

func TestPage(t *testing.T) {
	for _, in := range []string{
		`{"total":2,"hasMore":1,"data":[{"flowOrder":1},{"flowOrder":2}]}`,
		`{"total":"2","hasMore":true,"data":"[{\"flowOrder\":1},{\"flowOrder\":2}]"}`,
	} {
		var p Page[Payment]
		if err := json.Unmarshal([]byte(in), &p); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if p.Total != 2 || !p.HasMore || len(p.Data) != 2 || p.Data[1].FlowOrder != 2 {
			t.Errorf("%s: got %+v", in, p)
		}
	}
	for _, in := range []string{`{"total":0,"hasMore":0,"data":null}`, `{"data":""}`, `{}`} {
		var p Page[Payment]
		if err := json.Unmarshal([]byte(in), &p); err != nil || p.Data != nil {
			t.Errorf("%s: %+v, %v", in, p, err)
		}
	}
	for _, in := range []string{`[]`, `{"data":"[{"}`, `{"total":"x"}`} {
		var p Page[Payment]
		if err := json.Unmarshal([]byte(in), &p); err == nil {
			t.Errorf("%s: want error", in)
		}
	}
}

// pagingFlow is a fake Flow list endpoint that serves pages[i] for the i-th
// request and records the start parameter of each.
func pagingFlow(t *testing.T, pages ...string) (*Client, *[]string) {
	t.Helper()
	var starts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		starts = append(starts, r.URL.Query().Get("start"))
		io.WriteString(w, pages[min(len(starts), len(pages))-1])
	}))
	t.Cleanup(srv.Close)
	c, _ := NewClient(testKey, testSecret, WithBaseURL(srv.URL))
	return c, &starts
}

func TestAll(t *testing.T) {
	c, starts := pagingFlow(t,
		`{"total":3,"hasMore":1,"data":[{"customerId":"a"},{"customerId":"b"}]}`,
		`{"total":3,"hasMore":0,"data":[{"customerId":"c"}]}`,
	)
	opts := CustomerListOptions{Filter: "x"}
	var ids []string
	for cust, err := range All(t.Context(), c.Customers.List, opts) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, cust.CustomerID)
	}
	if fmt.Sprint(ids) != "[a b c]" || fmt.Sprint(*starts) != "[ 2]" {
		t.Fatalf("ids %v, starts %q", ids, *starts)
	}
	if opts.Start != 0 || opts.Limit != 0 {
		t.Fatalf("All changed the caller's options: %+v", opts)
	}

	*starts = nil
	for range All(t.Context(), c.Customers.List, opts) {
		break
	}
	if len(*starts) != 1 {
		t.Fatalf("breaking out must stop fetching: starts %q", *starts)
	}
}

func TestAllStops(t *testing.T) {
	boom := errors.New("boom")
	var errs []error
	for _, err := range All(t.Context(), func(context.Context, PaymentListOptions) (*Page[Payment], error) {
		return nil, boom
	}, PaymentListOptions{}) {
		errs = append(errs, err)
	}
	if !slices.Equal(errs, []error{boom}) {
		t.Fatalf("errs = %v", errs)
	}

	calls := 0
	for range All(t.Context(), func(_ context.Context, o PaymentListOptions) (*Page[Payment], error) {
		calls++
		if o.Limit != 100 {
			t.Errorf("limit = %d, want the default 100", o.Limit)
		}
		return &Page[Payment]{HasMore: true}, nil
	}, PaymentListOptions{}) {
		t.Fatal("no records expected")
	}
	if calls != 1 {
		t.Fatalf("an empty page claiming more must end the loop; calls = %d", calls)
	}
}

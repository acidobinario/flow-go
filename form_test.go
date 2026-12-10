package flow

import (
	"maps"
	"net/url"
	"testing"
	"time"
)

func TestEncodeForm(t *testing.T) {
	zero, no := 0, false
	type inner struct {
		Page int `form:"page"`
	}
	type all struct {
		inner
		Name     string            `form:"name,required"`
		Skipped  string            // no tag: never sent
		Empty    string            `form:"empty"`
		Count    int               `form:"count"`
		ID       int64             `form:"id"`
		Price    float64           `form:"price"`
		On       bool              `form:"on"`
		Off      *bool             `form:"off"`
		ZeroPtr  *int              `form:"zero"`
		NilPtr   *int              `form:"nil"`
		Day      time.Time         `form:"day"`
		Wait     time.Duration     `form:"wait"`
		Extra    map[string]string `form:"extra"`
		IDs      []int64           `form:"ids"`
		Interval Interval          `form:"interval"`
	}
	got, err := encodeForm(&all{
		inner: inner{Page: 2}, Name: "n", Skipped: "x", Count: 3, ID: 1 << 40, Price: 1.5,
		On: true, Off: &no, ZeroPtr: &zero, Day: time.Date(2026, 1, 2, 23, 0, 0, 0, time.UTC),
		Wait: 90 * time.Second, Extra: map[string]string{"k": "v"}, IDs: []int64{1, 2}, Interval: Weekly,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{
		"page": {"2"}, "name": {"n"}, "count": {"3"}, "id": {"1099511627776"}, "price": {"1.5"},
		"on": {"1"}, "off": {"0"}, "zero": {"0"}, "day": {"2026-01-02"}, "wait": {"90"},
		"extra": {`{"k":"v"}`}, "ids": {"[1,2]"}, "interval": {"2"},
	}
	if !maps.EqualFunc(got, want, func(a, b []string) bool { return a[0] == b[0] }) || len(got) != len(want) {
		t.Fatalf("\n got %v\nwant %v", got, want)
	}

	if _, err := encodeForm(all{}); err == nil || err.Error() != "Name is required" {
		t.Errorf("required: err = %v", err)
	}
	if _, err := encodeForm(struct {
		inner
		N string `form:"n,required"`
	}{}); err == nil {
		t.Error("required after embedded: want error")
	}
	if _, err := encodeForm(struct {
		in struct {
			N string `form:"n,required"`
		}
	}{}); err != nil {
		t.Errorf("untagged named struct must be skipped: %v", err)
	}
}

func TestEncodeFormOtherRequests(t *testing.T) {
	if v, err := encodeForm(nil); err != nil || len(v) != 0 {
		t.Errorf("nil: %v, %v", v, err)
	}

	in := url.Values{"a": {"1"}}
	v, err := encodeForm(in)
	v.Set("b", "2")
	if err != nil || in.Has("b") {
		t.Errorf("url.Values must be copied: %v, %v", in, err)
	}

	if v, err := encodeForm(param{"token", "T"}); err != nil || v.Get("token") != "T" {
		t.Errorf("param: %v, %v", v, err)
	}
	if _, err := encodeForm(param{"token", ""}); err == nil {
		t.Error("empty param: want error")
	}
}

func TestEncodeFormEmbeddedError(t *testing.T) {
	type inner struct {
		N string `form:"n,required"`
	}
	if _, err := encodeForm(struct{ inner }{}); err == nil {
		t.Error("required inside embedded struct: want error")
	}
}

func TestEncodeFormUnencodable(t *testing.T) {
	if _, err := encodeForm(struct {
		C chan int `form:"c"`
	}{make(chan int)}); err == nil {
		t.Error("want JSON encoding error")
	}
}

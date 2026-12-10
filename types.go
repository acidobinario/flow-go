package flow

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// Amount is a money amount as Flow returns it: sometimes a JSON number,
// sometimes a string such as "12000.00". Amount accepts both.
type Amount float64

// UnmarshalJSON accepts a number, a numeric string, an empty string or null.
func (a *Amount) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if unq, err := strconv.Unquote(s); err == nil {
		s = strings.TrimSpace(unq)
	}
	if s == "" || s == "null" {
		*a = 0
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("flow: invalid number %s", b)
	}
	*a = Amount(f)
	return nil
}

// Bool is a flag Flow sends as 1/0, "1"/"0" or true/false.
type Bool bool

// UnmarshalJSON accepts true, false, 1, 0, their quoted forms and null.
func (f *Bool) UnmarshalJSON(b []byte) error {
	switch strings.Trim(string(b), `"`) {
	case "true", "1":
		*f = true
	default:
		*f = false
	}
	return nil
}

// unmarshalInt decodes an enum Flow sends either as a number or as a numeric
// string.
func unmarshalInt[T ~int](b []byte, dst *T) error {
	var a Amount
	if err := a.UnmarshalJSON(b); err != nil {
		return err
	}
	*dst = T(a)
	return nil
}

// Optional is the free-form data attached to a payment through the
// "optional" parameter. Flow returns it as an object or as a string holding
// one; both decode here.
type Optional map[string]any

// UnmarshalJSON accepts an object, a string holding an object, an empty
// string or null.
func (o *Optional) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		_ = json.Unmarshal(b, &s) // the decoder already checked it is a valid string
		b = []byte(strings.TrimSpace(s))
	}
	if len(b) == 0 || string(b) == "null" {
		*o = nil
		return nil
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("flow: invalid optional data: %w", err)
	}
	*o = m
	return nil
}

// Page is one page of a paginated list.
type Page[T any] struct {
	// Total is the number of records across every page.
	Total int
	// HasMore reports whether there is a page after this one.
	HasMore bool
	// Data holds the records of this page.
	Data []T
}

// UnmarshalJSON decodes a Flow list. The API reference types "data" as an
// array but shows it as a string holding one; both decode here.
func (p *Page[T]) UnmarshalJSON(b []byte) error {
	var raw struct {
		Total   Amount          `json:"total"`
		HasMore Bool            `json:"hasMore"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	data := bytes.TrimSpace(raw.Data)
	if len(data) > 0 && data[0] == '"' {
		var s string
		_ = json.Unmarshal(data, &s) // the decoder already checked it is a valid string
		data = bytes.TrimSpace([]byte(s))
	}
	p.Total, p.HasMore, p.Data = int(raw.Total), bool(raw.HasMore), nil
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	return json.Unmarshal(data, &p.Data)
}

// ListOptions selects a page of a paginated list. Every list's options embed
// it.
type ListOptions struct {
	// Start is the offset of the first record.
	Start int `form:"start"`
	// Limit is the number of records per page: 10 when unset, at most 100.
	Limit int `form:"limit"`
}

func (o *ListOptions) listOptions() *ListOptions { return o }

// All iterates over every record of a paginated list, fetching pages of 100
// (or opts' Limit) as the loop needs them. Pass any List method:
//
//	for c, err := range flow.All(ctx, client.Customers.List, flow.CustomerListOptions{}) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(c.Name)
//	}
//
// Iteration stops at the first error, which is yielded.
func All[T, O any, P interface {
	*O
	listOptions() *ListOptions
}](ctx context.Context, list func(context.Context, O) (*Page[T], error), opts O) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		opts := opts // each loop over the iterator starts from the first page
		page := P(&opts).listOptions()
		page.Limit = cmp.Or(page.Limit, 100)
		for {
			p, err := list(ctx, opts)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range p.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !p.HasMore || len(p.Data) == 0 {
				return
			}
			page.Start += len(p.Data)
		}
	}
}

package flow

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// param is a request made of one required parameter, such as a token or an
// ID.
type param struct{ key, value string }

// encodeForm turns a request into Flow parameters. A request is nil,
// url.Values, a [param], or a struct whose fields carry `form:"name"` tags:
//
//   - zero values are left out, so unset optional parameters are not sent;
//     a non-nil pointer is always sent, for parameters where 0 means something
//   - `form:"name,required"` fails the call, before it reaches Flow, when the
//     value is zero
//   - bool becomes 1 or 0, time.Time yyyy-mm-dd, time.Duration whole seconds,
//     and maps, slices and structs JSON
//   - embedded structs are flattened
func encodeForm(req any) (url.Values, error) {
	switch r := req.(type) {
	case nil:
		return url.Values{}, nil
	case url.Values:
		return maps.Clone(r), nil
	case param:
		if r.value == "" {
			return nil, fmt.Errorf("%s is required", r.key)
		}
		return url.Values{r.key: {r.value}}, nil
	}
	v := url.Values{}
	return v, encodeStruct(v, reflect.Indirect(reflect.ValueOf(req)))
}

func encodeStruct(v url.Values, rv reflect.Value) error {
	for f, fv := range rv.Fields() {
		if f.Anonymous {
			if err := encodeStruct(v, fv); err != nil {
				return err
			}
			continue
		}
		name, opt, _ := strings.Cut(f.Tag.Get("form"), ",")
		if name == "" {
			continue
		}
		if fv.IsZero() {
			if opt == "required" {
				return fmt.Errorf("%s is required", f.Name)
			}
			continue
		}
		s, err := formValue(reflect.Indirect(fv))
		if err != nil {
			return fmt.Errorf("encoding %s: %w", f.Name, err)
		}
		v.Set(name, s)
	}
	return nil
}

func formValue(fv reflect.Value) (string, error) {
	switch x := fv.Interface().(type) {
	case time.Time:
		return x.Format(time.DateOnly), nil
	case time.Duration:
		return strconv.FormatInt(int64(x/time.Second), 10), nil
	}
	switch fv.Kind() {
	case reflect.String:
		return fv.String(), nil
	case reflect.Bool:
		if fv.Bool() {
			return "1", nil
		}
		return "0", nil
	case reflect.Int, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10), nil
	case reflect.Float64:
		return strconv.FormatFloat(fv.Float(), 'f', -1, 64), nil
	}
	b, err := json.Marshal(fv.Interface())
	return string(b), err
}

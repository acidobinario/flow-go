package flow

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// APIError is a non-200 response from Flow. Flow answers 400 for API errors
// (bad parameters, bad signature) and 401 for business errors (for example
// an order that does not exist).
type APIError struct {
	// Endpoint is the path that failed, such as "/payment/create".
	Endpoint string
	// HTTPStatus is the HTTP status code of the response.
	HTTPStatus int
	// Code is Flow's error code, 0 when the body did not carry one.
	Code int
	// Message is Flow's error message, or the raw body when it was not JSON.
	Message string
}

func (e *APIError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("flow: %s: %d %s (code %d)", e.Endpoint, e.HTTPStatus, e.Message, e.Code)
	}
	return fmt.Sprintf("flow: %s: %d %s", e.Endpoint, e.HTTPStatus, e.Message)
}

func newAPIError(endpoint string, status int, body []byte) *APIError {
	e := &APIError{Endpoint: endpoint, HTTPStatus: status}
	var parsed struct {
		Code    json.Number `json:"code"`
		Message string      `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Message != "" {
		code, _ := parsed.Code.Float64()
		e.Code, e.Message = int(code), parsed.Message
		return e
	}
	e.Message = string(body)
	if len(e.Message) > 512 {
		e.Message = e.Message[:512] + "…"
	}
	if e.Message == "" {
		e.Message = http.StatusText(status)
	}
	return e
}

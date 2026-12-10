package flow

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Base URLs of the Flow API.
const (
	ProductionURL = "https://www.flow.cl/api"
	SandboxURL    = "https://sandbox.flow.cl/api"
)

// maxResponseBytes caps how much of a Flow response is read into memory.
const maxResponseBytes = 8 << 20

// Client calls the Flow API. Its services group the endpoints the way Flow's
// reference does. A Client is safe for concurrent use.
type Client struct {
	Payments          *PaymentService
	Refunds           *RefundService
	Customers         *CustomerService
	Plans             *PlanService
	Subscriptions     *SubscriptionService
	SubscriptionItems *SubscriptionItemService
	Coupons           *CouponService
	Invoices          *InvoiceService
	Settlements       *SettlementService
	Merchants         *MerchantService

	apiKey     string
	secretKey  string
	baseURL    string
	httpClient *http.Client
}

// Option configures a [Client].
type Option func(*Client)

// WithSandbox points the client at Flow's sandbox. Sandbox keys only work
// against the sandbox and production keys only against production.
func WithSandbox() Option { return WithBaseURL(SandboxURL) }

// WithBaseURL points the client at another base URL, such as a test server.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient replaces the default HTTP client, which times out after 30
// seconds.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// NewClient returns a client for the production API, unless an [Option] says
// otherwise. The keys are in the Flow dashboard under "Mis datos".
func NewClient(apiKey, secretKey string, opts ...Option) (*Client, error) {
	if apiKey == "" || secretKey == "" {
		return nil, errors.New("flow: apiKey and secretKey are required")
	}
	c := &Client{
		apiKey:     apiKey,
		secretKey:  secretKey,
		baseURL:    ProductionURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Payments = &PaymentService{c}
	c.Refunds = &RefundService{c}
	c.Customers = &CustomerService{c}
	c.Plans = &PlanService{c}
	c.Subscriptions = &SubscriptionService{c}
	c.SubscriptionItems = &SubscriptionItemService{c}
	c.Coupons = &CouponService{c}
	c.Invoices = &InvoiceService{c}
	c.Settlements = &SettlementService{c}
	c.Merchants = &MerchantService{c}
	return c, nil
}

// Sign returns Flow's signature for params: the hex-encoded HMAC-SHA256,
// keyed by secretKey, of every name and value concatenated in ascending name
// order. The "s" parameter, which carries the signature, is skipped.
//
// The client signs every request itself. Sign is exported for code that has
// to reproduce a signature, such as a fake Flow server in tests.
func Sign(params url.Values, secretKey string) string {
	keys := slices.Sorted(maps.Keys(params))
	mac := hmac.New(sha256.New, []byte(secretKey))
	for _, k := range keys {
		if k != "s" {
			mac.Write([]byte(k + params.Get(k)))
		}
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// get calls a GET endpoint with req encoded as the query string.
func get[T any](ctx context.Context, c *Client, path string, req any) (*T, error) {
	return call[T](ctx, c, http.MethodGet, path, req)
}

// post calls a POST endpoint with req encoded as a form body.
func post[T any](ctx context.Context, c *Client, path string, req any) (*T, error) {
	return call[T](ctx, c, http.MethodPost, path, req)
}

func call[T any](ctx context.Context, c *Client, method, path string, req any) (*T, error) {
	params, err := encodeForm(req)
	if err != nil {
		return nil, fmt.Errorf("flow: %s: %w", path, err)
	}
	params.Set("apiKey", c.apiKey)
	params.Set("s", Sign(params, c.secretKey))

	endpoint, body := c.baseURL+path, io.Reader(nil)
	if method == http.MethodGet {
		endpoint += "?" + params.Encode()
	} else {
		body = strings.NewReader(params.Encode())
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, redact(path, err)
	}
	httpReq.Header.Set("Accept", "application/json")
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, redact(path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("flow: %s: reading response: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, newAPIError(path, resp.StatusCode, raw)
	}
	out := new(T)
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, fmt.Errorf("flow: %s: decoding response: %w", path, err)
	}
	return out, nil
}

// redact strips the query string, which carries the API key and signature of
// GET requests, from a URL error: errors end up in logs.
func redact(path string, err error) error {
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		urlErr.URL = path
	}
	return fmt.Errorf("flow: %s: %w", path, err)
}

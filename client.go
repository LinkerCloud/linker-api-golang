// Package linkercloud provides a Go client for the Linker Cloud Public API.
//
// # Authentication
//
// All requests are authenticated via an API key passed as the "apikey" HTTP
// header. You should receive your key from your operator or Linker customer
// service.
//
// # Usage
//
//	client := linkercloud.New("https://api-mycompany.linker.shop", "my-api-key")
//
//	orders, err := client.Orders.List(ctx, linkercloud.ListOrdersOptions{Limit: 50})
package linkercloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout         = 30 * time.Second
	defaultMaxResponseSize = 10 << 20 // 10 MB
	headerAPIKey           = "apikey"
	headerAccept           = "Accept"
	headerContentType      = "Content-Type"
	headerUserAgent        = "User-Agent"
	modulePath             = "github.com/linkercloud/linker-api-golang"
	contentTypeJSON        = "application/json"
)

// Client is the Linker Cloud API client. Create one with [New] and use the
// service fields to interact with specific API resources.
//
// Client is safe for concurrent use.
type Client struct {
	baseURL         string
	httpClient      *http.Client
	maxResponseSize int64

	// Orders provides access to order management endpoints.
	Orders *OrdersService
	// OrderReturns provides access to order return endpoints.
	OrderReturns *OrderReturnsService
	// OrderAttachments provides access to order attachment endpoints.
	OrderAttachments *OrderAttachmentsService
	// OrderTransitions provides access to order state transition endpoints.
	OrderTransitions *OrderTransitionsService
	// Packing provides access to packing container and material endpoints.
	Packing *PackingService
	// Products provides access to product management endpoints.
	Products *ProductsService
	// Stock provides access to stock and inventory endpoints.
	Stock *StockService
	// Shipments provides access to delivery and shipment endpoints.
	Shipments *ShipmentsService
	// Tracking provides access to tracking number endpoints.
	Tracking *TrackingService
	// Pickups provides access to pickup scheduling endpoints.
	Pickups *PickupsService
	// SupplierOrders provides access to inbound/supplier order endpoints.
	SupplierOrders *SupplierOrdersService
	// Workflows provides access to workflow endpoints.
	Workflows *WorkflowsService
	// Sequences provides access to sequence endpoints.
	Sequences *SequencesService
	// Webhooks provides access to integration webhook endpoints.
	Webhooks *WebhooksService
}

// Option configures a [Client].
type Option func(*clientConfig)

type clientConfig struct {
	httpClient      *http.Client
	timeout         time.Duration
	maxResponseSize int64
	timeoutSet      bool
	allowInsecure   bool
}

// WithHTTPClient sets a custom [http.Client] to use for all requests.
// Use this to configure proxies, custom TLS settings, or test transports.
func WithHTTPClient(hc *http.Client) Option {
	return func(cfg *clientConfig) { cfg.httpClient = hc }
}

// WithTimeout sets the per-request timeout. Defaults to 30 s.
// Note: the Linker Cloud API gateway enforces a 30 s maximum — requests
// exceeding this will receive a 50x from the gateway regardless of this setting.
func WithTimeout(d time.Duration) Option {
	return func(cfg *clientConfig) { cfg.timeout = d; cfg.timeoutSet = true }
}

// WithMaxResponseSize sets the maximum response body size in bytes.
// A response larger than this fails with an error instead of being decoded.
// Defaults to 10 MB; zero or negative values keep the default.
func WithMaxResponseSize(n int64) Option {
	return func(cfg *clientConfig) {
		if n > 0 {
			cfg.maxResponseSize = n
		}
	}
}

// WithInsecureHTTP allows the API key to be sent over plain HTTP to hosts
// other than loopback. Without it, a client whose base URL is http:// and not
// a loopback address refuses to send requests, so that the key never travels
// in cleartext by accident. Use it only on trusted networks, e.g. an
// in-cluster service URL.
func WithInsecureHTTP() Option {
	return func(cfg *clientConfig) { cfg.allowInsecure = true }
}

// New creates a new [Client] targeting the given baseURL and authenticating
// with apiKey.
//
// baseURL should be the root of the Linker Cloud instance, e.g.
// "https://api-mycompany.linker.shop". A trailing slash is handled
// automatically.
//
// apiKey is passed on every request as the "apikey" HTTP header.
func New(baseURL, apiKey string, opts ...Option) *Client {
	cfg := &clientConfig{timeout: defaultTimeout, maxResponseSize: defaultMaxResponseSize}
	for _, o := range opts {
		o(cfg)
	}

	// If a custom HTTP client was provided but no explicit timeout, inherit
	// the client's timeout. Fall back to the default if it's zero.
	if cfg.httpClient != nil && !cfg.timeoutSet {
		cfg.timeout = cfg.httpClient.Timeout
		if cfg.timeout == 0 {
			cfg.timeout = defaultTimeout
		}
	}

	base := strings.TrimRight(baseURL, "/")

	// Wrap the caller-supplied transport (or the default one) so the API key is
	// injected, but only into requests addressed to the configured base URL.
	transport := &authTransport{
		apiKey:        apiKey,
		allowInsecure: cfg.allowInsecure,
	}
	if cfg.httpClient != nil {
		transport.inner = cfg.httpClient.Transport
	}
	if u, err := url.Parse(base); err == nil {
		transport.scheme, transport.host = normalizedOrigin(u)
	}

	hc := &http.Client{
		Timeout:   cfg.timeout,
		Transport: transport,
	}
	if cfg.httpClient != nil {
		hc.CheckRedirect = cfg.httpClient.CheckRedirect
		hc.Jar = cfg.httpClient.Jar
	}

	c := &Client{
		baseURL:         base,
		httpClient:      hc,
		maxResponseSize: cfg.maxResponseSize,
	}

	c.Orders = &OrdersService{client: c}
	c.OrderReturns = &OrderReturnsService{client: c}
	c.OrderAttachments = &OrderAttachmentsService{client: c}
	c.OrderTransitions = &OrderTransitionsService{client: c}
	c.Packing = &PackingService{client: c}
	c.Products = &ProductsService{client: c}
	c.Stock = &StockService{client: c}
	c.Shipments = &ShipmentsService{client: c}
	c.Tracking = &TrackingService{client: c}
	c.Pickups = &PickupsService{client: c}
	c.SupplierOrders = &SupplierOrdersService{client: c}
	c.Workflows = &WorkflowsService{client: c}
	c.Sequences = &SequencesService{client: c}
	c.Webhooks = &WebhooksService{client: c}

	return c
}

// authTransport injects the Linker Cloud API key header into requests whose
// scheme and host match the client's base URL. Requests to any other origin,
// such as a redirect to another host or a downgrade from https to http, are
// sent without the key.
type authTransport struct {
	apiKey        string
	scheme        string // lower-case scheme of the base URL
	host          string // lower-case host:port of the base URL, port always set
	allowInsecure bool
	inner         http.RoundTripper // nil means http.DefaultTransport
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	inner := t.inner
	if inner == nil {
		inner = http.DefaultTransport
	}

	scheme, host := normalizedOrigin(req.URL)
	if t.host == "" || scheme != t.scheme || host != t.host {
		return inner.RoundTrip(req)
	}
	if scheme == "http" && !t.allowInsecure && !isLoopback(req.URL.Hostname()) {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, errInsecureHTTP
	}

	// Clone the request to avoid mutating the original (required by RoundTripper contract).
	clone := req.Clone(req.Context())
	clone.Header.Set(headerAPIKey, t.apiKey)
	return inner.RoundTrip(clone)
}

var errInsecureHTTP = errors.New("linkercloud: refusing to send the API key over plain HTTP to a non-loopback host; use an https:// base URL or WithInsecureHTTP")

// normalizedOrigin returns the lower-case scheme and host:port of u, filling in
// the default port for http and https.
func normalizedOrigin(u *url.URL) (scheme, host string) {
	scheme = strings.ToLower(u.Scheme)
	hostname := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "" {
		switch scheme {
		case "https":
			port = "443"
		case "http":
			port = "80"
		}
	}
	return scheme, net.JoinHostPort(hostname, port)
}

// isLoopback reports whether hostname is "localhost" or a loopback IP address.
func isLoopback(hostname string) bool {
	if strings.EqualFold(hostname, "localhost") {
		return true
	}
	ip := net.ParseIP(hostname)
	return ip != nil && ip.IsLoopback()
}

// doRequest is the single HTTP choke-point used by all services.
//
// It builds and executes an HTTP request, decodes a successful (2xx) response
// into result (if non-nil), and returns an [*APIError] for any non-2xx status.
//
// On a 429 (Too Many Requests) response, it honours the Retry-After header and
// retries exactly once. If the retry also fails, the error is returned normally.
//
// params are appended to the URL as query parameters.
// body, if non-nil, is JSON-encoded and sent as the request body.
// result, if non-nil, receives the JSON-decoded response body on success.
func (c *Client) doRequest(ctx context.Context, method, path string, params url.Values, body, result any) error {
	_, respBody, err := c.send(ctx, method, path, params, body)
	if err != nil {
		return err
	}
	return decodeResult(respBody, result)
}

// decodeResult JSON-decodes respBody into result when both are non-empty.
func decodeResult(respBody []byte, result any) error {
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("linkercloud: decode response: %w", err)
		}
	}
	return nil
}

// send executes the request (with the single 429 retry) and returns the
// status code and raw body of a 2xx response. Non-2xx responses are returned
// as an [*APIError].
func (c *Client) send(ctx context.Context, method, path string, params url.Values, body any) (int, []byte, error) {
	if err := checkPath(path); err != nil {
		return 0, nil, err
	}
	u := c.baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	var buf []byte
	if body != nil {
		var err error
		buf, err = json.Marshal(body)
		if err != nil {
			return 0, nil, fmt.Errorf("linkercloud: marshal request body: %w", err)
		}
	}

	for attempt := 0; attempt < 2; attempt++ {
		var bodyReader io.Reader
		if buf != nil {
			bodyReader = bytes.NewReader(buf)
		}

		req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
		if err != nil {
			return 0, nil, fmt.Errorf("linkercloud: build request: %w", err)
		}
		req.Header.Set(headerAccept, contentTypeJSON)
		req.Header.Set(headerUserAgent, userAgent)
		if buf != nil {
			req.Header.Set(headerContentType, contentTypeJSON)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return 0, nil, fmt.Errorf("linkercloud: execute request: %w", err)
		}

		// Read one byte more than the limit so an oversized body is detected
		// instead of being decoded as if it were complete.
		readLimit := c.maxResponseSize
		if readLimit < math.MaxInt64 {
			readLimit++
		}
		respBody, err := io.ReadAll(io.LimitReader(resp.Body, readLimit))
		resp.Body.Close()
		if err != nil {
			return 0, nil, fmt.Errorf("linkercloud: read response body: %w", err)
		}
		if int64(len(respBody)) > c.maxResponseSize {
			return 0, nil, fmt.Errorf("linkercloud: response body exceeds %d bytes (HTTP %d); raise the limit with WithMaxResponseSize", c.maxResponseSize, resp.StatusCode)
		}

		// On 429, retry once after honouring Retry-After.
		if resp.StatusCode == http.StatusTooManyRequests && attempt == 0 {
			if err := sleepRetryAfter(ctx, resp.Header); err != nil {
				// Keep both causes: errors.Is(err, ctx.Err()) and
				// errors.As(err, **APIError) / IsTooManyRequests work.
				return 0, nil, fmt.Errorf("linkercloud: waiting to retry after HTTP 429: %w (last response: %w)", err, newAPIError(resp.StatusCode, respBody))
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return 0, nil, newAPIError(resp.StatusCode, respBody)
		}
		return resp.StatusCode, respBody, nil
	}
	panic("unreachable")
}

// userAgent identifies this library, and its version when the consuming
// binary records one in its build info, e.g. "linker-api-golang/v0.1.0".
var userAgent = func() string {
	ua := "linker-api-golang"
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range bi.Deps {
			if dep.Path == modulePath && dep.Version != "" {
				return ua + "/" + dep.Version
			}
		}
	}
	return ua
}()

// checkPath rejects request paths with empty, "." or ".." segments. They come
// from empty or dot-only IDs (e.g. Orders.Get(ctx, "")) and would address a
// different resource: "/orders/" is redirected to the order list.
func checkPath(path string) error {
	for _, seg := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("linkercloud: invalid request path %q: empty or dot-only ID", path)
		}
	}
	return nil
}

const maxRetryAfter = 30 * time.Second

// sleepRetryAfter waits for the duration specified by the Retry-After header.
// Returns nil on successful wait, or ctx.Err() if the context is cancelled.
func sleepRetryAfter(ctx context.Context, h http.Header) error {
	d := parseRetryAfter(h.Get("Retry-After"))
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// parseRetryAfter parses a Retry-After header value as either integer seconds
// or an HTTP-date. Returns 1 s on missing/invalid values, capped at 30 s.
func parseRetryAfter(val string) time.Duration {
	if val == "" {
		return time.Second
	}
	if secs, err := strconv.Atoi(val); err == nil {
		d := time.Duration(secs) * time.Second
		if d > maxRetryAfter {
			return maxRetryAfter
		}
		if d <= 0 {
			return time.Second
		}
		return d
	}
	if t, err := http.ParseTime(val); err == nil {
		d := time.Until(t)
		if d > maxRetryAfter {
			return maxRetryAfter
		}
		if d <= 0 {
			return time.Second
		}
		return d
	}
	return time.Second
}

// newAPIError creates an [*APIError] from a status code and raw response body,
// extracting a human-readable message from JSON when possible.
func newAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
		Body:       strings.TrimSpace(string(body)),
	}
	var parsed struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Message != "" {
		apiErr.Message = parsed.Message
	}
	return apiErr
}

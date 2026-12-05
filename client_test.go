package linkercloud

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestNew_defaults(t *testing.T) {
	c := New("https://api-example.linker.shop", "test-key")

	if c.baseURL != "https://api-example.linker.shop" {
		t.Errorf("baseURL: got %q", c.baseURL)
	}
	if c.Orders == nil || c.Products == nil || c.Stock == nil {
		t.Error("expected all services to be initialised")
	}
}

func TestNew_trailingSlashStripped(t *testing.T) {
	c := New("https://api-example.linker.shop/", "key")
	if c.baseURL != "https://api-example.linker.shop" {
		t.Errorf("trailing slash not stripped: %q", c.baseURL)
	}
}

func TestNew_withTimeout(t *testing.T) {
	c := New("https://api-example.linker.shop", "key", WithTimeout(5*time.Second))
	if c.httpClient.Timeout != 5*time.Second {
		t.Errorf("timeout: got %v, want 5s", c.httpClient.Timeout)
	}
}

func TestNew_withCustomHTTPClient(t *testing.T) {
	var viaCustom bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	custom := &http.Client{
		Timeout: 10 * time.Second,
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			viaCustom = true
			return http.DefaultTransport.RoundTrip(r)
		}),
	}
	c := New(srv.URL, "key", WithHTTPClient(custom))
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !viaCustom {
		t.Error("request did not go through the custom client's transport")
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDoRequest_setsUserAgent(t *testing.T) {
	var got string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
	})
	_ = c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, nil)
	if !strings.HasPrefix(got, "linker-api-golang") {
		t.Errorf("User-Agent: got %q", got)
	}
}

func TestAuthTransport_injectsAPIKey(t *testing.T) {
	const wantKey = "my-secret-api-key"
	var gotKey string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get(headerAPIKey)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("null"))
	}))
	defer srv.Close()

	c := New(srv.URL, wantKey)
	if err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotKey != wantKey {
		t.Errorf("apikey header: got %q, want %q", gotKey, wantKey)
	}
}

func TestDoRequest_decodesJSONResponse(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload{Name: "hello"})
	}))
	defer srv.Close()

	c := New(srv.URL, "key")
	var got payload
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "hello" {
		t.Errorf("Name: got %q, want %q", got.Name, "hello")
	}
}

func TestDoRequest_returnsAPIErrorOnNon2xx(t *testing.T) {
	cases := []struct {
		code int
		body string
	}{
		{400, "bad request"},
		{401, "unauthorized"},
		{404, "not found"},
		{500, "server error"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(http.StatusText(tc.code), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, tc.body, tc.code)
			}))
			defer srv.Close()

			c := New(srv.URL, "key")
			err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, nil)
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			apiErr, ok := err.(*APIError)
			if !ok {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.code {
				t.Errorf("StatusCode: got %d, want %d", apiErr.StatusCode, tc.code)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	c := New(srv.URL, "key")
	err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, nil)

	if !IsNotFound(err) {
		t.Errorf("IsNotFound: got false, want true for err=%v", err)
	}
	if IsUnauthorized(err) {
		t.Error("IsUnauthorized should be false")
	}
}

func TestDoRequest_encodesRequestBody(t *testing.T) {
	type payload struct {
		Value int `json:"value"`
	}

	var gotBody payload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	c := New(srv.URL, "key")
	if err := c.doRequest(context.Background(), http.MethodPost, "/x", nil, payload{Value: 42}, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotBody.Value != 42 {
		t.Errorf("body value: got %d, want 42", gotBody.Value)
	}
}

func TestDoRequest_appendsQueryParams(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(srv.URL, "key")
	params := url.Values{"limit": {"50"}, "filters[order_status]": {"Y"}}
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", params, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if want := "filters%5Border_status%5D=Y&limit=50"; gotQuery != want {
		t.Errorf("query: got %q, want %q", gotQuery, want)
	}
}

func TestClient_maxResponseSize(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Write a JSON body that exceeds 16 bytes.
		w.Write([]byte(`{"data":"` + strings.Repeat("x", 100) + `"}`))
	})
	c.maxResponseSize = 16

	var result map[string]any
	err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, &result)
	if err == nil {
		t.Fatal("expected error from truncated response, got nil")
	}
	if !strings.Contains(err.Error(), "exceeds 16 bytes") {
		t.Errorf("expected size-limit error, got: %v", err)
	}
}

// A body cut at the limit could be a valid JSON prefix and decode "successfully".
func TestClient_maxResponseSize_noSilentPrefixDecode(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`12345678901234567890`))
	})
	c.maxResponseSize = 5
	var n int64
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, &n); err == nil {
		t.Fatalf("expected size-limit error, decoded %d", n)
	}
}

func TestClient_maxResponseSize_exactlyAtLimit(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"a":"bc"}`)) // 10 bytes
	})
	c.maxResponseSize = 10
	var out map[string]string
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, &out); err != nil {
		t.Fatalf("body of exactly the limit must succeed: %v", err)
	}
}

func TestClient_maxResponseSize_maxInt64(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"a":"b"}`))
	})
	c.maxResponseSize = math.MaxInt64
	var out map[string]string
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, &out); err != nil || out["a"] != "b" {
		t.Fatalf("got %v, %v", out, err)
	}
}

func TestWithMaxResponseSize_nonPositiveKeepsDefault(t *testing.T) {
	for _, n := range []int64{0, -1} {
		c := New("https://api-example.linker.shop", "k", WithMaxResponseSize(n))
		if c.maxResponseSize != defaultMaxResponseSize {
			t.Errorf("WithMaxResponseSize(%d): got %d, want default", n, c.maxResponseSize)
		}
	}
}

func TestClient_retryAfterContextErrorPropagates(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "10")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := c.doRequest(ctx, http.MethodGet, "/x", nil, nil, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("want context.DeadlineExceeded, got: %v", err)
	}
	if !IsTooManyRequests(err) {
		t.Errorf("want IsTooManyRequests, got: %v", err)
	}
}

func TestClient_retryOn429(t *testing.T) {
	var calls int
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})

	var result map[string]any
	err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, &result)
	if err != nil {
		t.Fatalf("expected success after retry, got: %v", err)
	}
	if calls != 2 {
		t.Errorf("expected 2 requests, got %d", calls)
	}
}

func TestClient_retryOn429_maxOneRetry(t *testing.T) {
	var calls int
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	})

	err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, nil)
	if !IsTooManyRequests(err) {
		t.Fatalf("expected IsTooManyRequests, got: %v", err)
	}
	if calls != 2 {
		t.Errorf("expected exactly 2 requests, got %d", calls)
	}
}

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		val  string
		want time.Duration
	}{
		{"", time.Second},
		{"2", 2 * time.Second},
		{"0", time.Second},
		{"-5", time.Second},
		{"999", 30 * time.Second},
		{"garbage", time.Second},
	}
	for _, tt := range tests {
		got := parseRetryAfter(tt.val)
		if got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.val, got, tt.want)
		}
	}
}

func TestAPIError_messageExtraction(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":400,"message":"field required"}`))
	})

	err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Message != "field required" {
		t.Errorf("Message: got %q, want %q", apiErr.Message, "field required")
	}
	if apiErr.Body == "" {
		t.Error("Body should contain full response")
	}
	if !strings.Contains(apiErr.Error(), "field required") {
		t.Errorf("Error() should contain message: %s", apiErr.Error())
	}
}

func TestAPIError_noMessage(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	})

	err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Message != "" {
		t.Errorf("Message should be empty for non-JSON body, got %q", apiErr.Message)
	}
	if apiErr.Error() != "linkercloud: HTTP 500" {
		t.Errorf("Error(): got %q, want %q", apiErr.Error(), "linkercloud: HTTP 500")
	}
}

func TestNew_inheritsClientTimeout(t *testing.T) {
	custom := &http.Client{Timeout: 15 * time.Second}
	c := New("https://example.com", "key", WithHTTPClient(custom))
	if c.httpClient.Timeout != 15*time.Second {
		t.Errorf("Timeout: got %v, want 15s", c.httpClient.Timeout)
	}
}

func TestNew_explicitTimeoutOverridesClient(t *testing.T) {
	custom := &http.Client{Timeout: 15 * time.Second}
	c := New("https://example.com", "key", WithHTTPClient(custom), WithTimeout(5*time.Second))
	if c.httpClient.Timeout != 5*time.Second {
		t.Errorf("Timeout: got %v, want 5s", c.httpClient.Timeout)
	}
}

func TestService_rejectsEmptyAndDotIDs(t *testing.T) {
	var calls int
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write([]byte(`{}`))
	})
	ctx := context.Background()
	for _, id := range []string{"", ".", ".."} {
		if _, err := c.Orders.Get(ctx, id); err == nil || !strings.Contains(err.Error(), "invalid request path") {
			t.Errorf("Orders.Get(%q): want invalid path error, got %v", id, err)
		}
		if err := c.Orders.Cancel(ctx, id); err == nil {
			t.Errorf("Orders.Cancel(%q): want error", id)
		}
		if err := c.OrderTransitions.Apply(ctx, "1", id); err == nil {
			t.Errorf("OrderTransitions.Apply(1, %q): want error", id)
		}
	}
	// IDs containing slashes are escaped, not rejected.
	if _, err := c.Orders.Get(ctx, "a/b"); err != nil {
		t.Errorf("Orders.Get(a/b): %v", err)
	}
	if calls != 1 {
		t.Errorf("want exactly 1 request to reach the server, got %d", calls)
	}
}

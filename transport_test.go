package linkercloud

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// recordingTransport records the apikey header of every request it carries
// and answers 200 with an empty JSON object.
type recordingTransport struct {
	keys map[string]string // URL -> apikey header
}

func (rt *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if rt.keys == nil {
		rt.keys = map[string]string{}
	}
	rt.keys[req.URL.String()] = req.Header.Get(headerAPIKey)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(`{}`)),
		Request:    req,
	}, nil
}

func TestAuthTransport_originMatching(t *testing.T) {
	cases := []struct {
		name    string
		base    string
		reqURL  string
		wantKey bool
	}{
		{"same origin", "https://api-x.linker.shop", "https://api-x.linker.shop/public-api/v1/orders", true},
		{"host case-insensitive", "https://API-X.linker.shop", "https://api-x.linker.shop/a", true},
		{"explicit default port", "https://api-x.linker.shop", "https://api-x.linker.shop:443/a", true},
		{"other host", "https://api-x.linker.shop", "https://evil.example.com/a", false},
		{"sibling tenant", "https://api-x.linker.shop", "https://api-y.linker.shop/a", false},
		{"https to http downgrade", "https://api-x.linker.shop", "http://api-x.linker.shop/a", false},
		{"other port", "https://api-x.linker.shop", "https://api-x.linker.shop:8443/a", false},
		{"loopback http allowed", "http://127.0.0.1:8080", "http://127.0.0.1:8080/a", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := &recordingTransport{}
			c := New(tc.base, "secret", WithHTTPClient(&http.Client{Transport: rec}))
			req, _ := http.NewRequest(http.MethodGet, tc.reqURL, nil)
			if _, err := c.httpClient.Transport.RoundTrip(req); err != nil {
				t.Fatalf("RoundTrip: %v", err)
			}
			got := rec.keys[tc.reqURL]
			if tc.wantKey && got != "secret" {
				t.Errorf("want key sent, got %q", got)
			}
			if !tc.wantKey && got != "" {
				t.Errorf("key leaked to %s", tc.reqURL)
			}
		})
	}
}

func TestAuthTransport_doesNotMutateCallerRequest(t *testing.T) {
	rec := &recordingTransport{}
	c := New("https://api-x.linker.shop", "secret", WithHTTPClient(&http.Client{Transport: rec}))
	req, _ := http.NewRequest(http.MethodGet, "https://api-x.linker.shop/a", nil)
	_, _ = c.httpClient.Transport.RoundTrip(req)
	if req.Header.Get(headerAPIKey) != "" {
		t.Error("caller's request was mutated")
	}
}

func TestAuthTransport_refusesPlainHTTPToNonLoopback(t *testing.T) {
	rec := &recordingTransport{}
	c := New("http://api-x.linker.shop", "secret", WithHTTPClient(&http.Client{Transport: rec}))
	err := c.doRequest(context.Background(), http.MethodGet, "/a", nil, nil, nil)
	if !errors.Is(err, errInsecureHTTP) {
		t.Fatalf("want errInsecureHTTP, got %v", err)
	}
	if len(rec.keys) != 0 {
		t.Fatalf("request reached the transport: %v", rec.keys)
	}
}

func TestAuthTransport_withInsecureHTTPAllowsPlainHTTP(t *testing.T) {
	rec := &recordingTransport{}
	c := New("http://linker-api.svc.cluster.local", "secret",
		WithHTTPClient(&http.Client{Transport: rec}), WithInsecureHTTP())
	if err := c.doRequest(context.Background(), http.MethodGet, "/a", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := rec.keys["http://linker-api.svc.cluster.local/a"]; got != "secret" {
		t.Errorf("key not sent with WithInsecureHTTP, got %q", got)
	}
}

// A custom client with a nil Transport (the zero value) used to panic.
func TestNew_customClientWithNilTransport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "k", WithHTTPClient(&http.Client{Timeout: 5 * time.Second}))
	if err := c.doRequest(context.Background(), http.MethodGet, "/x", nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// End-to-end: a real cross-host redirect (127.0.0.1 -> localhost) must not
// carry the key, while a same-origin redirect must.
func TestAuthTransport_redirects(t *testing.T) {
	var leaked, sameOrigin string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get(headerAPIKey)
		w.Write([]byte(`{}`))
	}))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cross":
			http.Redirect(w, r, otherURL+"/steal", http.StatusFound)
		case "/same":
			http.Redirect(w, r, "/target", http.StatusFound)
		case "/target":
			sameOrigin = r.Header.Get(headerAPIKey)
			w.Write([]byte(`{}`))
		}
	}))
	defer api.Close()

	c := New(api.URL, "super-secret")
	_ = c.doRequest(context.Background(), http.MethodGet, "/cross", nil, nil, nil)
	if leaked != "" {
		t.Errorf("API key sent to redirect target on another host: %q", leaked)
	}
	_ = c.doRequest(context.Background(), http.MethodGet, "/same", nil, nil, nil)
	if sameOrigin != "super-secret" {
		t.Errorf("same-origin redirect lost the key: %q", sameOrigin)
	}
}

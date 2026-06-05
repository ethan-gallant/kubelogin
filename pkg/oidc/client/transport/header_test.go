package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithHeader_RoundTrip(t *testing.T) {
	t.Run("sets default Accept header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "http://example.com/hello", nil)
		base := &mockTransport{resp: &http.Response{}}
		transport := &WithHeader{Base: base}
		if _, err := transport.RoundTrip(req); err != nil {
			t.Fatalf("RoundTrip error: %s", err)
		}
		if got := base.req.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept header wants %q but %q", "application/json", got)
		}
	})

	t.Run("applies request headers", func(t *testing.T) {
		req := httptest.NewRequest("GET", "http://example.com/hello", nil)
		base := &mockTransport{resp: &http.Response{}}
		transport := &WithHeader{
			Base:           base,
			RequestHeaders: map[string]string{"Origin": "http://localhost"},
		}
		if _, err := transport.RoundTrip(req); err != nil {
			t.Fatalf("RoundTrip error: %s", err)
		}
		if got := base.req.Header.Get("Origin"); got != "http://localhost" {
			t.Errorf("Origin header wants %q but %q", "http://localhost", got)
		}
		if got := base.req.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept header wants %q but %q", "application/json", got)
		}
	})

	t.Run("request headers override default Accept", func(t *testing.T) {
		req := httptest.NewRequest("GET", "http://example.com/hello", nil)
		base := &mockTransport{resp: &http.Response{}}
		transport := &WithHeader{
			Base:           base,
			RequestHeaders: map[string]string{"Accept": "application/jwk-set+json"},
		}
		if _, err := transport.RoundTrip(req); err != nil {
			t.Fatalf("RoundTrip error: %s", err)
		}
		if got := base.req.Header.Get("Accept"); got != "application/jwk-set+json" {
			t.Errorf("Accept header wants %q but %q", "application/jwk-set+json", got)
		}
	})
}

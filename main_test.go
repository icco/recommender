package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContentSecurityPolicy(t *testing.T) {
	h := newSecure().Handler(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://recommend.example.com/", nil))
	if got := rec.Header().Get("Content-Security-Policy"); got != csp {
		t.Errorf("Content-Security-Policy = %q, want %q", got, csp)
	}
}

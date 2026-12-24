package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithCSPAddsHeader(t *testing.T) {
	called := false
	handler := withCSP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		_, _ = w.Write([]byte("ok"))
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if !called {
		t.Fatal("next handler was not called")
	}
	if rec.Header().Get("Content-Security-Policy") != contentSecurityPolicy {
		t.Fatalf("unexpected CSP header: %q", rec.Header().Get("Content-Security-Policy"))
	}
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("unexpected response: %d %q", rec.Code, rec.Body.String())
	}
}

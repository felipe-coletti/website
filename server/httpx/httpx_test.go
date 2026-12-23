package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	handler := CORS("http://localhost:5173", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name, method, host, origin, preflight string
		status                                int
		allowOrigin                           string
	}{
		{"no origin", "GET", "example.com", "", "", 200, ""},
		{"same origin module script", "GET", "example.com", "https://example.com", "", 200, ""},
		{"same origin with port", "GET", "127.0.0.1:8080", "http://127.0.0.1:8080", "", 200, ""},
		{"allowed dev origin", "GET", "localhost:8080", "http://localhost:5173", "", 200, "http://localhost:5173"},
		{"allowed preflight", "OPTIONS", "localhost:8080", "http://localhost:5173", "GET", 204, "http://localhost:5173"},
		{"other origin gets no CORS headers", "GET", "example.com", "https://evil.com", "", 200, ""},
		{"other origin preflight", "OPTIONS", "example.com", "https://evil.com", "PUT", 403, ""},
	}

	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/api/about", nil)
		req.Host = c.host
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		if c.preflight != "" {
			req.Header.Set("Access-Control-Request-Method", c.preflight)
		}

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != c.status || rec.Header().Get("Access-Control-Allow-Origin") != c.allowOrigin {
			t.Errorf("%s: got %d %q, want %d %q", c.name, rec.Code, rec.Header().Get("Access-Control-Allow-Origin"), c.status, c.allowOrigin)
		}
	}
}

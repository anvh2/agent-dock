package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPAuthentication(t *testing.T) {
	const token = "test-token"
	handler := httpHandler(token, "127.0.0.1:8080", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		auth, host, origin string
		want int
	}{
		{"", "127.0.0.1:8080", "", 401},
		{"Bearer wrong", "127.0.0.1:8080", "", 401},
		{"Bearer test-token", "evil.example", "", 403},
		{"Bearer test-token", "127.0.0.1:8080", "https://evil.example", 403},
		{"Bearer test-token", "127.0.0.1:8080", "", 200},
	} {
		req := httptest.NewRequest("POST", "http://"+tc.host+"/mcp", nil)
		req.Header.Set("Authorization", tc.auth)
		req.Header.Set("Origin", tc.origin)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("status %d, want %d", rec.Code, tc.want)
		}
	}
}

// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetAllowedOrigins(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{
			name:  "defaults when unset or empty",
			value: "",
			want:  []string{"http://localhost:3000", "http://localhost:5173"},
		},
		{
			name:  "defaults when only whitespace and commas",
			value: " ,  , ",
			want:  []string{"http://localhost:3000", "http://localhost:5173"},
		},
		{
			name:  "parses comma-separated origins with whitespace",
			value: " https://viz.example.com , http://localhost:3000 , ",
			want:  []string{"https://viz.example.com", "http://localhost:3000"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CORS_ALLOW_ORIGINS", tc.value)

			got := getAllowedOrigins()
			if !slices.Equal(got, tc.want) {
				t.Fatalf("getAllowedOrigins() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestNewRouterCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("CORS_ALLOW_ORIGINS", "https://viz.example.com")

	router := newRouter()

	allowedReq := httptest.NewRequest(http.MethodOptions, "/commits", nil)
	allowedReq.Header.Set("Origin", "https://viz.example.com")
	allowedReq.Header.Set("Access-Control-Request-Method", http.MethodPost)
	allowedRec := httptest.NewRecorder()
	router.ServeHTTP(allowedRec, allowedReq)

	if allowedRec.Code != http.StatusNoContent {
		t.Fatalf("allowed status = %d, want %d", allowedRec.Code, http.StatusNoContent)
	}
	if got := allowedRec.Header().Get("Access-Control-Allow-Origin"); got != "https://viz.example.com" {
		t.Fatalf("allowed Access-Control-Allow-Origin = %q, want %q", got, "https://viz.example.com")
	}

	blockedReq := httptest.NewRequest(http.MethodOptions, "/commits", nil)
	blockedReq.Header.Set("Origin", "https://untrusted.example.com")
	blockedReq.Header.Set("Access-Control-Request-Method", http.MethodPost)
	blockedRec := httptest.NewRecorder()
	router.ServeHTTP(blockedRec, blockedReq)

	if blockedRec.Code != http.StatusForbidden {
		t.Fatalf("untrusted status = %d, want %d", blockedRec.Code, http.StatusForbidden)
	}
	if got := blockedRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("untrusted Access-Control-Allow-Origin = %q, want empty", got)
	}

	t.Setenv("CORS_ALLOW_ORIGINS", "")
	defaultRouter := newRouter()
	defaultReq := httptest.NewRequest(http.MethodOptions, "/commits", nil)
	defaultReq.Header.Set("Origin", "http://localhost:3000")
	defaultReq.Header.Set("Access-Control-Request-Method", http.MethodPost)
	defaultRec := httptest.NewRecorder()
	defaultRouter.ServeHTTP(defaultRec, defaultReq)

	if defaultRec.Code != http.StatusNoContent {
		t.Fatalf("default origin status = %d, want %d", defaultRec.Code, http.StatusNoContent)
	}
	if got := defaultRec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("default Access-Control-Allow-Origin = %q, want %q", got, "http://localhost:3000")
	}
}

func TestNewHTTPServerTimeouts(t *testing.T) {
	t.Parallel()

	handler := http.NewServeMux()
	srv := newHTTPServer(":8080", handler)

	if srv.Addr != ":8080" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":8080")
	}
	if srv.Handler != handler {
		t.Error("Handler does not match argument")
	}
	if srv.ReadHeaderTimeout != defaultReadHeaderTimeout {
		t.Errorf("ReadHeaderTimeout = %v, want %v", srv.ReadHeaderTimeout, defaultReadHeaderTimeout)
	}
	if srv.ReadTimeout != defaultReadTimeout {
		t.Errorf("ReadTimeout = %v, want %v", srv.ReadTimeout, defaultReadTimeout)
	}
	if srv.WriteTimeout != defaultWriteTimeout {
		t.Errorf("WriteTimeout = %v, want %v", srv.WriteTimeout, defaultWriteTimeout)
	}
	if srv.IdleTimeout != defaultIdleTimeout {
		t.Errorf("IdleTimeout = %v, want %v", srv.IdleTimeout, defaultIdleTimeout)
	}
}

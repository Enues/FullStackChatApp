package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSameOriginMiddlewareAllowsSameOriginRequest(t *testing.T) {
	handler := sameOriginMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	request := httptest.NewRequest(http.MethodGet, "http://chat.example/api/v1/auth", nil)
	request.Header.Set("Origin", "http://chat.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("same-origin response should not need CORS headers, got %q", got)
	}
}

func TestSameOriginMiddlewareRejectsCrossOriginRequest(t *testing.T) {
	handler := sameOriginMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("cross-origin request must not reach the handler")
	}))
	request := httptest.NewRequest(http.MethodGet, "http://chat.example/api/v1/login", nil)
	request.Header.Set("Origin", "https://attacker.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected status %d for cross-origin request, got %d", http.StatusForbidden, response.Code)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no CORS allow-origin header, got %q", got)
	}
}

func TestSameOriginMiddlewareAllowsRequestsWithoutOriginHeader(t *testing.T) {
	handler := sameOriginMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	request := httptest.NewRequest(http.MethodGet, "http://chat.example/api/v1/auth", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

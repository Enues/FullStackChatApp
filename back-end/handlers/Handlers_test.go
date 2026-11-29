package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestWebSocketRejectsSeparateViteOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = connection.Close()
		}
	}))
	defer server.Close()

	requestHeader := http.Header{"Origin": []string{"http://localhost:5173"}}
	connection, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), requestHeader)
	if err == nil {
		_ = connection.Close()
		t.Fatal("expected separate Vite origin to be rejected")
	}
	if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("expected HTTP %d for separate origin, got %#v", http.StatusForbidden, response)
	}
}

func TestWebSocketRejectsUnlistedOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = connection.Close()
		}
	}))
	defer server.Close()

	requestHeader := http.Header{"Origin": []string{"https://attacker.example"}}
	connection, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), requestHeader)
	if err == nil {
		_ = connection.Close()
		t.Fatal("expected unlisted origin to be rejected")
	}
	if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("expected HTTP %d for unlisted origin, got %#v", http.StatusForbidden, response)
	}
}

func TestWebSocketAllowsSameOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = connection.Close()
		}
	}))
	defer server.Close()

	requestHeader := http.Header{"Origin": []string{server.URL}}
	connection, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), requestHeader)
	if err != nil {
		t.Fatalf("expected same-origin request to upgrade, got %v", err)
	}
	_ = connection.Close()
}

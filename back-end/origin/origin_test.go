package origin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsAllowedSameOriginHTTP(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://chat.example:5000/api/v1/auth", nil)
	if !IsAllowed("http://chat.example:5000", req, nil) {
		t.Fatal("expected exact same-origin HTTP request to be allowed")
	}
	if IsAllowed("https://chat.example:5000", req, nil) {
		t.Fatal("expected scheme mismatch without TLS/forwarded proto to be rejected")
	}
}

func TestIsAllowedBehindHTTPSReverseProxy(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://chat.example/api/v1/auth", nil)
	req.Header.Set("X-Forwarded-Proto", "https")

	if !IsAllowed("https://chat.example", req, nil) {
		t.Fatal("expected https origin matching Host with X-Forwarded-Proto: https to be allowed")
	}
	if IsAllowed("https://attacker.example", req, nil) {
		t.Fatal("expected different host to remain rejected even with X-Forwarded-Proto: https")
	}
}

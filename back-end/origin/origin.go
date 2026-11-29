package origin

import (
	"net/http"
	"net/url"
	"strings"
)

func IsAllowed(requestOrigin string, request *http.Request, allowedOrigins []string) bool {
	if requestOrigin == "" || request == nil {
		return false
	}
	if isSameOrigin(requestOrigin, request) {
		return true
	}
	for _, allowedOrigin := range allowedOrigins {
		if requestOrigin == allowedOrigin {
			return true
		}
	}
	return false
}

func isSameOrigin(requestOrigin string, request *http.Request) bool {
	parsedOrigin, err := url.Parse(requestOrigin)
	if err != nil || parsedOrigin.Host == "" || parsedOrigin.User != nil || parsedOrigin.Path != "" || parsedOrigin.RawQuery != "" || parsedOrigin.Fragment != "" {
		return false
	}
	if parsedOrigin.Scheme != "http" && parsedOrigin.Scheme != "https" {
		return false
	}

	requestScheme := "http"
	if request.TLS != nil {
		requestScheme = "https"
	}
	return strings.EqualFold(parsedOrigin.Scheme, requestScheme) && strings.EqualFold(parsedOrigin.Host, request.Host)
}

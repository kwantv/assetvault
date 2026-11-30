package server

import (
	"net/http"
	"net/url"
)

func ValidateOrigin(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			default:
				next.ServeHTTP(w, r)
				return
			}

			requestOrigin := r.Header.Get("Origin")

			// Referer is a fallback for clients that don't send Origin
			if requestOrigin == "" {
				if referer := r.Header.Get("Referer"); referer != "" {
					parsed, err := url.Parse(referer)
					if err != nil || parsed.Scheme == "" || parsed.Host == "" {
						http.Error(w, "invalid request origin", http.StatusForbidden)
						return
					}
					requestOrigin = parsed.Scheme + "://" + parsed.Host
				}
			}

			// Requests without Origin or Referer are allowed for non-browser clients
			// Browsers normally send Origin on state-changing requests
			if requestOrigin != "" && requestOrigin != allowedOrigin {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

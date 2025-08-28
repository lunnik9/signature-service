package api

import (
	"net/http"
)

// methodNotAllowedHandler is a middleware that rejects requests with unsupported HTTP methods.
func methodNotAllowedHandler(allowedMethod string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == allowedMethod {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Allow", allowedMethod)
		WriteErrorResponse(w, http.StatusMethodNotAllowed, []string{
			http.StatusText(http.StatusMethodNotAllowed),
		})
	})
}

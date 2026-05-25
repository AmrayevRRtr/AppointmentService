package middleware

import (
	"net/http"
	"strings"
)

// AllowMethods rejects requests whose HTTP method is not in the allowed list.
// Responds with 405 Method Not Allowed and an Allow header.
func AllowMethods(methods ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(methods))
	allowList := make([]string, 0, len(methods))
	for _, m := range methods {
		m = strings.ToUpper(strings.TrimSpace(m))
		if m == "" {
			continue
		}
		allowed[m] = struct{}{}
		allowList = append(allowList, m)
	}
	allowHeader := strings.Join(allowList, ", ")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := allowed[r.Method]; !ok {
				w.Header().Set("Allow", allowHeader)
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

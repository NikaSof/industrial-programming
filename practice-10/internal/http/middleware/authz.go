package middleware

import (
	"github.com/go-chi/chi/v5"
	"net/http"
)

func AuthZRoles(allowed ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := ClaimsFrom(r.Context())
			if !ok {
				Error(w, 401, "unauthorized")
				return
			}
			for _, role := range allowed {
				if c.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			Error(w, 403, "forbidden")
		})
	}
}
func OwnProfile(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := ClaimsFrom(r.Context())
		if !ok {
			Error(w, 401, "unauthorized")
			return
		}
		if c.Role != "admin" && (c.Role != "user" || chi.URLParam(r, "id") != c.Subject) {
			Error(w, 403, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

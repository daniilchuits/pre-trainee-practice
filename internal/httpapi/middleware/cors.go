package middleware

import (
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func CORS(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set(httpapi.AllowOrigin, origin)
		}

		w.Header().Set(
			httpapi.AllowHeaders,
			httpapi.Allowed,
		)
		next.ServeHTTP(w, r)
	})
}

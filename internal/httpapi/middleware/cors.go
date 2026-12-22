package middleware

import (
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func CORS(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set(httpapi.AllowOriginMsg, origin)
		}

		w.Header().Set(
			httpapi.AllowHeadersMsg,
			httpapi.Allowed,
		)
		w.Header().Set(
			httpapi.AllowMethodsMsg,
			httpapi.AllowMethodsList,
		)
		next.ServeHTTP(w, r)
	})
}

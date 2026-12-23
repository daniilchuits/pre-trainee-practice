package middleware

import (
	"net/http"
	"os"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
)

func Auth(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		currApiKey := r.Header.Get("X-API-Key")
		if currApiKey == "" {
			handlers.WriteError(
				w,
				http.StatusUnauthorized,
				httpapi.Unauthorized,
				"empty api-key",
			)
			return
		}

		mustApiKey := os.Getenv("API_KEY")
		if currApiKey != mustApiKey {
			handlers.WriteError(
				w,
				http.StatusUnauthorized,
				httpapi.Unauthorized,
				"api-key in request and must api-key differ",
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

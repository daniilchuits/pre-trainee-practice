package middleware

import (
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
)

func (rl *rateLimiter) RateLimit(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if ok := rl.allow(r.RemoteAddr, httpapi.MaxRequests); !ok {
			handlers.WriteError(
				w,
				http.StatusTooManyRequests,
				httpapi.RateLimit,
				"Retry-After: 60",
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

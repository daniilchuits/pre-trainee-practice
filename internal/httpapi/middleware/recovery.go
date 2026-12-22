package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
)

func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			start := time.Now()
			defer func() {
				if rec := recover(); rec != nil {
					handlers.WriteError(
						w,
						http.StatusInternalServerError,
						handlers.Internal,
						"panic occured",
					)
					logger.Error(
						"panic recovered",
						"method", r.Method,
						"path", r.URL.Path,
						"duration_ms", time.Since(start),
						"ip", r.RemoteAddr,
					)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

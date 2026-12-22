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

			resp := &respWriter{ResponseWriter: w, code: http.StatusOK}
			start := time.Now()
			defer func() {
				if rec := recover(); rec != nil {
					handlers.WriteError(
						resp,
						http.StatusInternalServerError,
						handlers.Internal,
						"panic occured",
					)
					logger.Error(
						"panic recovered",
						"method", r.Method,
						"path", r.URL.Path,
						"status", resp.code,
						"duration_ms", time.Since(start),
						"ip", r.RemoteAddr,
					)
				}
			}()

			// if WriteHeader was not used at all, status code will be 200
			next.ServeHTTP(resp, r)
		})
	}
}

package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

func Logging(logger *slog.Logger) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			resp := &respWriter{ResponseWriter: w, code: 200}
			start := time.Now()
			next.ServeHTTP(resp, r)
			if resp.code < 300 {
				logger.Info(
					"request info",
					"method", r.Method,
					"path", r.URL.Path,
					"status", resp.code,
					"duration_ms", time.Since(start),
					"ip", r.RemoteAddr,
				)
			} else {
				logger.Error(
					"request info",
					"method", r.Method,
					"path", r.URL.Path,
					"status", resp.code,
					"duration_ms", time.Since(start),
					"ip", r.RemoteAddr,
				)
			}
		})
	}
}

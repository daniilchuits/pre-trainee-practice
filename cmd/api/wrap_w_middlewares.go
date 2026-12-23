package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/middleware"
)

func wrap(
	logger *slog.Logger,
	rl *middleware.RateLimiter,
	h http.Handler,
) http.Handler {

	if os.Getenv("API_KEY") == "" && os.Getenv("APP_ENV") == "dev" {
		return middleware.Chain(
			h,
			middleware.Recovery(logger),
			middleware.Logging(logger),
			middleware.CORS,
			rl.RateLimit,
		)
	}

	return middleware.Chain(
		h,
		middleware.Recovery(logger),
		middleware.Logging(logger),
		middleware.CORS,
		middleware.Auth,
		rl.RateLimit,
	)
}

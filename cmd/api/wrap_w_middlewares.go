package main

import (
	"log/slog"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/middleware"
)

func wrap(
	logger *slog.Logger,
	rl *middleware.RateLimiter,
	h http.Handler,
) http.Handler {

	return middleware.Chain(
		h,
		middleware.Recovery(logger),
		middleware.Logging(logger),
		middleware.CORS,
		middleware.Auth,
		rl.RateLimit,
	)
}

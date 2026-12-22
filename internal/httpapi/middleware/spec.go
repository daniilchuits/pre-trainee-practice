package middleware

import "net/http"

func Chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {}

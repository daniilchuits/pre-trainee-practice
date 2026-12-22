package middleware

import "net/http"

func Chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {

	for i := 0; i < len(mw)-1; i++ {
		h = mw[i](h)
	}
	return h
}

package middleware

import (
	"net/http"
)

func Recovery(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if r := recover(); r != nil {

			}
		}()

		next.ServeHTTP(w, r)
	})
}

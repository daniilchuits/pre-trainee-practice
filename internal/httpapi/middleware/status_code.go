package middleware

import "net/http"

type respWriter struct {
	http.ResponseWriter
	code int
}

// wrap WriteHeader to save status code, and than use
// original WriteHeader in it
// so I could save status code
func (r *respWriter) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

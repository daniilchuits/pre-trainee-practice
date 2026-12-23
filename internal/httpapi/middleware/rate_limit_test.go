package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimit(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/app", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Nothing")
	})

	rl := NewRateLimiter(2)
	handler := rl.RateLimit(mux)

	for i := 0; i < 3; i++ {

		req := httptest.NewRequest(
			http.MethodGet,
			"/app",
			nil,
		)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if i < 2 && rec.Code != 200 {
			t.Fatalf(
				"Unexpected rec.Code, want 200, got %d",
				rec.Code,
			)
		} else if i == 2 && rec.Code != 429 {
			t.Fatalf(
				"Unexpected rec.Code, want 429, got %d",
				rec.Code,
			)
		}
	}
}

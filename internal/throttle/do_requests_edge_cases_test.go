package throttle

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDoEdgeCases(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "/ok")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		fmt.Fprint(w, "slow")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	okUrl := srv.URL + "/ok"

	const (
		n          = 0
		maxRetries = 1
		perSec     = 5
	)

	t.Run("ctx canceled immediately", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		resps := Do(
			ctx,
			client,
			okUrl,
			n,
			perSec,
			maxRetries,
		)
		if len(resps) != 0 {
			t.Fatalf(
				"Unexpected len of resps, want 0, got %d",
				len(resps),
			)
		}
	})

	t.Run("ctx deadline, but should be request", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			time.Second,
		)
		defer cancel()

		resps := Do(
			ctx,
			client,
			okUrl,
			n,
			perSec,
			maxRetries,
		)
		if len(resps) != maxRetries {
			t.Fatalf(
				"Unexpected len of resps, want %d, got %d",
				maxRetries, len(resps),
			)
		}
	})
}

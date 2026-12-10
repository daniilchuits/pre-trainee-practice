package demofetch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestDuplicateURLs(t *testing.T) {

	var requestsCount atomic.Int32

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		requestsCount.Add(1)
		fmt.Fprint(w, "<html><title>OK</title></html>")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := srv.Client()

	urls := []string{
		srv.URL + "/ok",
		srv.URL + "/ok",
		srv.URL + "/new",
	}

	_ = fetch.Fetch(
		context.Background(),
		client,
		urls,
		1,
	)

	if requestsCount.Load() != 2 {
		// we are testing thaat request are not cached
		// so the two requests by the srv.URL+"/ok" must
		// increment requestsCount both
		t.Fatalf(
			"Requests are cached, must be 2 independent requests, there were %d of them",
			requestsCount.Load(),
		)
	}
}

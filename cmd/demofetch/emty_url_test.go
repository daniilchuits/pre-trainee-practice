package demofetch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestEmptyUrl(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/non-empty-url", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "OK")
	})

	srv := httptest.NewServer(mux)
	client := srv.Client()

	var urls []string = nil

	res := fetch.Fetch(
		context.Background(),
		client,
		urls,
		1,
	)

	switch {
	case len(res) != 0: // second case will not execute if the first one will work :D
		t.Fatalf("Expected empty results, got len=%d", len(res))
	case res != nil:
		t.Fatalf("Expected nil-slice result, got: %v", res)
	}
}

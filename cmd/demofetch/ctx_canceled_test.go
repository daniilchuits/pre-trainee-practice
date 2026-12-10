package demofetch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestCtxCanceled(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><title>OK</title></html>")
	})

	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><title>Hello!</title></html>")
	})

	mux.HandleFunc("/golang", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><title>Golang.org</title></html>")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	urls := []string{
		srv.URL + "/ok",
		srv.URL + "/hello",
		srv.URL + "/golang",
	}

	expResult := []fetch.Result{
		{
			URL: urls[0],
			Err: context.Canceled,
		},
		{
			URL: urls[1],
			Err: context.Canceled,
		},
		{
			URL: urls[2],
			Err: context.Canceled,
		},
	}

	results := fetch.Fetch(
		ctx,
		client,
		urls,
		3,
	)

	for i := range urls {

		got := results[i]
		if got.URL != expResult[i].URL {
			t.Fatalf("Unexpected url, must be %s, got %s", expResult[i].URL, got.URL)
		}
		if !errors.Is(got.Err, expResult[i].Err) {
			t.Fatalf("Unexpected error, must be %v, got %v", expResult[i].Err, got.Err)
		}
	}
}

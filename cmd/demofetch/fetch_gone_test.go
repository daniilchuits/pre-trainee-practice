package demofetch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestFetchGone(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/gone", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><title>Close</title></html>")
	})

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><title>OK</title></html>")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := srv.Client()

	urls := []string{
		srv.URL + "/gone",
	}

	result := fetch.Fetch(
		context.Background(),
		client,
		urls,
		1,
	)

	expRes := fetch.Result{
		URL:    urls[0],
		Status: 200,
		Title:  "Close",
	}

	for i := range urls {
		got := result[i] // linek result and url again, than link expected result

		if got.URL != expRes.URL {
			t.Fatalf("Got unexpected url, wanted %s, got: %s", expRes.URL, got.URL)
		}

		if got.Status != expRes.Status {
			t.Errorf(
				"Got unexpected status by url %s, want %d, got: %d",
				got.URL, expRes.Status, got.Status,
			)
		}

		switch got.Title {
		case "Start":
			srv.Start()
		case "Close":
			srv.Close()
		}

		if got.Title != expRes.Title {
			t.Errorf(
				"Got unexpected title by url %s, want '%s', got '%s'",
				got.URL, expRes.Title, got.Title,
			)
		}
	}

	// after closing the server using title "Close", I will try to request it

	urls = []string{
		srv.URL + "/ok",
	}

	result = fetch.Fetch(
		context.Background(),
		client,
		urls,
		1,
	)

	expResSrvClose := fetch.Result{
		URL: urls[0],
	}

	for i := range urls {
		got := result[i]

		if got.URL != expResSrvClose.URL {
			t.Fatalf(
				"Got unexpected url after closing the srv, want %s, got: %s",
				expResSrvClose.URL, got.URL,
			)
		}

		var urlErr *url.Error

		if got.Err != nil {
			// thought about `it got.Err != http.ErrServerClosed`
			// but httptest.Srv.Close should return url.Error
			if errors.As(got.Err, &urlErr) {
				t.Logf("Error type: %T", got.Err)
			} else {
				t.Errorf("Unexpected error, want %T, got: %T", urlErr, got.Err)
			}
		}
	}

}

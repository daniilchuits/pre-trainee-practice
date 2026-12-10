package demofetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestBodyWithoutTitle(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/empty-body", func(w http.ResponseWriter, r *http.Request) {
		_ = struct{}{}
	})

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	urls := []string{
		srv.URL + "/empty-body",
		srv.URL + "/ok",
		srv.URL + "/",
		srv.URL,
	}

	expResult := fetch.Result{
		Status: 200,
		Title:  "",
	}

	results := fetch.Fetch(
		context.Background(),
		client,
		urls,
		1,
	)

	for i := range urls {
		got := results[i]

		if got.URL != urls[i] {
			t.Fatalf(
				"Unexpected url, must be %s, got %s",
				urls[i], got.URL,
			)
		}
		if got.Status != expResult.Status {
			t.Errorf(
				"Unexpected status, must be %d, got %d",
				expResult.Status, got.Status,
			)
		}
		if got.Title != expResult.Title {
			t.Errorf(
				"Must be empty title. Url: %s, title: %s",
				got.URL, got.Title,
			)
		}
	}
}

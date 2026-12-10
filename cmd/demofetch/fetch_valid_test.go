package demofetch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestFetchValid(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><title>Hello</title></html>")
	})

	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(80 * time.Millisecond)
		fmt.Fprintln(w, "<html><title>Slow</title></html>")
	})

	mux.HandleFunc("/err", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	srv := httptest.NewServer(mux)
	// one server with multiple paths, did own server for every path
	defer srv.Close()

	urls := []string{
		srv.URL + "/ok",
		srv.URL + "/slow",
		srv.URL + "/err",
	}

	client := srv.Client()

	results := fetch.Fetch(
		context.Background(),
		client,
		urls,
		2,
	)

	if len(results) != len(urls) {
		t.Fatalf("Unexpected len of results, expected %d, got: %d", len(urls), len(results))
	}

	testcases := []struct {
		name   string
		status int
		title  string
	}{
		{"OK request", 200, "Hello"},
		{"slow request", 200, "Slow"},
		{"error request", 500, ""},
	}

	for i, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			got := results[i]
			// linking element from results and the exact url with it expected result

			if got.URL != urls[i] {
				t.Errorf("URL: got %s, want %s", got.URL, urls[i])
			}

			if got.Status != tt.status {
				t.Errorf("Status: got %d, want %d", got.Status, tt.status)
			}

			if got.Title != tt.title {
				t.Errorf("Title: got %q, want %q", got.Title, tt.title)
			}

			if got.Err != nil {
				t.Errorf("unexpected error: %v", got.Err)
			}

			if got.Duration <= 0 {
				t.Errorf("expected positive duration, got %v", got.Duration)
			}
		})
	}

}

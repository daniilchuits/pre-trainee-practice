package demofetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/fetch"
)

func TestConcurrencyCap(t *testing.T) {

	mux := http.NewServeMux()
	timeToSleep := 30 * time.Millisecond
	const (
		totalReqs = 10
		semCap    = 3
	)
	now := time.Now()

	var n atomic.Int32
	mux.HandleFunc("/increment", func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		time.Sleep(timeToSleep)
		n.Add(-1)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	urls := make([]string, totalReqs)

	for i := range urls {
		urls[i] = srv.URL + "/increment"
	}

	results := fetch.Fetch(
		context.Background(),
		client,
		urls,
		semCap,
	)

	if n.Load() != 0 {
		t.Fatalf("Atomic num != 0, it is %d", n.Load())
	}

	for i := range results {
		if results[i].URL != srv.URL+"/increment" {
			t.Errorf(
				"Unexpected url, it is %s", results[i].URL,
			)
		}
		if results[i].Status != 200 {
			t.Errorf(
				"Unexpected status code, url: %s, got: %d",
				results[i].URL, results[i].Status,
			)
		}
		if results[i].Title != "" {
			t.Errorf(
				"Unexpected title, must be empty, url: %s, got: %s",
				results[i].URL, results[i].Title,
			)
		}
		if results[i].Err != nil {
			t.Errorf(
				"Unexpected error, must be nil, url: %s, got: %v",
				results[i].URL, results[i].Err,
			)
		}
	}

	minDuration := timeToSleep * totalReqs / semCap
	totalTimeDuration := time.Since(now)

	if totalTimeDuration < minDuration {
		t.Fatalf(
			"Unexpected total time, must be minimum %v, got %v",
			minDuration, totalTimeDuration,
		)
	}
}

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

func TestLimit(t *testing.T) {

	mux := http.NewServeMux()

	timeToSleep := 100 * time.Millisecond
	const totalReqs = 8

	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(timeToSleep)
		fmt.Fprintln(w, "<html><title>Slow</title></html>")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	urls := make([]string, totalReqs)
	for i := range urls {
		urls[i] = srv.URL + "/slow"
	}

	results := fetch.Fetch(
		context.Background(),
		client,
		urls,
		1,
	)

	var totalDuration time.Duration

	for i := range results {
		totalDuration += results[i].Duration
	}

	minDuration := timeToSleep * time.Duration(totalReqs)

	if minDuration > totalDuration {
		t.Fatalf(
			"For %d slow requests, min time to get a response is %v, got %v",
			totalReqs, minDuration, totalDuration,
		)
	}
}

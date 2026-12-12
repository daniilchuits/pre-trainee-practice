package throttle

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSingleRequest(t *testing.T) { // added happy path, add edge cases

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Everything is ok")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	urls := make([]string, 5)
	for i := range urls {
		urls[i] = srv.URL + "/ok"
	}

	for _, url := range urls {

		resp := singleRequest(
			context.Background(),
			client,
			url,
			0,
		)

		expResp := Response{
			ID:       1,
			Status:   200,
			Attempts: 0,
		}

		if resp.ID != expResp.ID {
			t.Errorf(
				"Unexpected id, want %d, got %d",
				expResp.ID, resp.ID,
			)
		}
		if resp.Status != expResp.Status {
			t.Errorf(
				"Unexpected status, want %d, got %d",
				expResp.Status, resp.Status,
			)
		}
		if resp.Attempts != expResp.Attempts {
			t.Errorf(
				"Unexpected attempts, want %d, got %d",
				expResp.Attempts, resp.Attempts,
			)
		}
		if resp.Duration < 0 {
			t.Errorf(
				"Unexpected duration, want > 0, got %d",
				resp.Duration,
			)
		}
		if resp.Err != nil {
			t.Errorf(
				"Unexpected error, want nil-error, got %v",
				resp.Err,
			)
		}
	}
}

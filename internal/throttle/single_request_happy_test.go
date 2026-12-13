package throttle

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSingleRequestHappyPath(t *testing.T) { // added happy path, add edge cases

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Everything is ok")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Second)
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("/no-answer", func(w http.ResponseWriter, r *http.Request) {})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	n := 0
	retries := 1

	testcases := []struct {
		name string
		url  string
	}{
		{"ok path", srv.URL + "/ok"},
		{"slow but ok", srv.URL + "/slow"},
		{"no response-body in handler but ok", srv.URL + "/no-answer"},
	}

	for _, tt := range testcases {

		t.Run(tt.name, func(t *testing.T) {

			resp, _ := singleRequest(
				context.Background(),
				client,
				tt.url,
				n,
				retries,
			)

			expResp := Response{
				ID:       1,
				Status:   200,
				Attempts: 1,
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
		})

	}
}

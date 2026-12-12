package throttle

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSingleRequestEdgeCases(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "OK")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(10 * time.Second):
			fmt.Fprint(w, "slow")
		case <-r.Context().Done():
			return
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := srv.Client()
	normalUrl := srv.URL + "/ok"
	slowUrl := srv.URL + "/slow"

	ctx, cancel := context.WithTimeout(
		context.Background(), 6*time.Second,
	)
	defer cancel()

	expRes := Response{
		ID:       1,
		Status:   200,
		Attempts: 0,
	}

	t.Run("nil client", func(t *testing.T) {
		resp := singleRequest(ctx, nil, normalUrl, 0)
		if resp.ID != expRes.ID {
			t.Fatalf(
				"Unexpected ID, want %d, got %d",
				expRes.ID, resp.ID,
			)
		}
		if resp.Attempts != expRes.Attempts {
			t.Fatalf(
				"Unexpected attempts, want %d, got %d",
				expRes.Attempts, resp.ID,
			)
		}
		if resp.Status == 0 {
			t.Fatal(
				"Unexpected status code, got 0",
			)
		}
		if resp.Err != nil {
			t.Fatalf(
				"Unexpected err, want nil, got %v",
				resp.Err,
			)
		}
	})

	t.Run("slow request", func(t *testing.T) {
		resp := singleRequest(ctx, client, slowUrl, 0)
		if resp.ID != expRes.ID {
			t.Fatalf(
				"Unexpected ID, want %d, got %d",
				expRes.ID, resp.ID,
			)
		}
		if resp.Attempts != expRes.Attempts {
			t.Fatalf(
				"Unexpected attempts, want %d, got %d",
				expRes.Attempts, resp.ID,
			)
		}
		if resp.Status != 0 {
			t.Fatalf(
				"Unexpected status code, response was slow, so the code must be 0, it is %d",
				resp.Status,
			)
		}
		if !errors.Is(resp.Err, context.DeadlineExceeded) {
			t.Fatalf(
				"Unexpected err, want %v, got %v",
				context.DeadlineExceeded, resp.Err,
			)
		}
	})
}

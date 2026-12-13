package throttle

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDoHappyPath(t *testing.T) {

	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	url := srv.URL + "/ok"
	n := 0
	perSec := 1
	maxRetries := 1

	resps := Do(
		context.Background(),
		client,
		url,
		n,
		perSec,
		maxRetries,
	)

	if len(resps) != 1 {
		t.Fatalf(
			"Unexpected len of resps, want 1, got %d",
			len(resps),
		)
	}
	got := resps[0]

	expResp := Response{
		ID:       1,
		Status:   200,
		Attempts: 1,
	}

	if got.ID != expResp.ID {
		t.Fatalf(
			"Unexpected id, want %d, got %d",
			expResp.ID, got.ID,
		)
	}
	if got.Status != expResp.Status {
		t.Fatalf(
			"Unexpected status, want %d, got %d",
			expResp.Status, got.Status,
		)
	}
	if got.Attempts != expResp.Attempts {
		t.Errorf(
			"Unexpected attempts, want %d, got %d",
			expResp.Attempts, got.Attempts,
		)
	}
	if got.Duration < 0 {
		t.Errorf(
			"Unexpected duration, want > 0, got %v",
			got.Duration,
		)
	}
	if got.Err != nil {
		t.Errorf(
			"Unexpected error, want nil, got %v",
			got.Err,
		)
	}
}

package throttle

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDoConcurrency(t *testing.T) {

	tts := time.Second
	start := time.Now()

	mux := http.NewServeMux()

	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(tts)
		fmt.Print(w, "ok")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()

	slowUrl := srv.URL + "/slow"
	const (
		n          = 0
		perSec     = 0
		maxRetries = 2
	)

	resps1 := Do(
		context.Background(),
		client,
		slowUrl,
		n,
		perSec,
		maxRetries,
	)
	resps2 := Do(
		context.Background(),
		client,
		slowUrl,
		n,
		perSec,
		maxRetries,
	)

	if len(resps1) != 1 {
		t.Fatalf(
			"Unexpected len of resps1, want 1, got %d",
			len(resps1),
		)
	}
	if len(resps2) != 1 {
		t.Fatalf(
			"Unexpected len of resps2, want 1, got %d",
			len(resps2),
		)
	}

	expDuration := 2 * tts
	duration := resps1[0].Duration + resps2[0].Duration
	if expDuration > duration {
		t.Errorf(
			"Wrong duration, want > %v, got %v (compare with sum of durations)",
			expDuration, duration,
		)
	}
	if expDuration > time.Since(start) {
		t.Errorf(
			"Wrong duration, want > %v, got %v (compare with time.Since(start))",
			expDuration, time.Since(start),
		)
	}

}

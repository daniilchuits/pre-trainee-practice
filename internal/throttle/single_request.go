package throttle

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func singleRequest(
	ctx context.Context,
	client *http.Client,
	url string,
	retries int,
) Response {

	if client == nil {
		client = http.DefaultClient
	}

	now := time.Now()
	var res Response
	res.ID = retries + 1
	res.StartedAt = now
	res.Attempts = retries

	req, err := http.NewRequest(
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		res.Err = err
		res.Duration = time.Since(now)
		return res
	}
	resp, err := client.Do(req)
	if err != nil {
		res.Err = err
		res.Duration = time.Since(now)
		return res
	}
	defer resp.Body.Close()

	res.Status = resp.StatusCode
	if resp.StatusCode != 200 {
		res.Err = fmt.Errorf("Wrong status code, want 200, got %d", resp.StatusCode)
	}
	res.Duration = time.Since(now)
	return res
}

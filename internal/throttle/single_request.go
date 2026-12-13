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

	now := time.Now()
	res := Response{
		ID:        retries + 1,
		StartedAt: now,
		Attempts:  retries,
	}
	responseChan := make(chan Response, 1)

	go func() {

		if client == nil {
			client = http.DefaultClient
		}

		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodGet,
			url,
			nil,
		)
		if err != nil {
			res.Err = err
			res.Duration = time.Since(now)
			responseChan <- res
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			res.Err = err
			res.Duration = time.Since(now)
			responseChan <- res
			return
		}
		defer resp.Body.Close()

		res.Status = resp.StatusCode
		if resp.StatusCode != 200 {
			res.Err = fmt.Errorf(
				"Wrong status code, want 200, got %d",
				resp.StatusCode,
			)
		}
		res.Duration = time.Since(now)
		responseChan <- res
	}()

	select {
	case <-ctx.Done():
		res.Err = ctx.Err()
		return res
	case resp := <-responseChan:
		return resp
	}
}

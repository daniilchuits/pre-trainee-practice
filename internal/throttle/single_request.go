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
	n int,
	maxRetries int,
) (Response, bool) {

	now := time.Now()
	res := Response{
		ID:        n + 1,
		StartedAt: now,
		Attempts:  maxRetries,
	}
	if n >= maxRetries {
		return Response{}, false
	}

	type signal struct {
		Response
		SigErr error
	}

	responseChan := make(chan signal, 1)
	var retriable bool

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
			responseChan <- signal{
				Response: res,
				SigErr:   err,
			}
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			res.Err = err
			res.Duration = time.Since(now)
			responseChan <- signal{
				Response: res,
				SigErr:   err,
			}
			return
		}
		defer resp.Body.Close()

		res.Status = resp.StatusCode
		if resp.StatusCode != 200 {
			res.Err = fmt.Errorf(
				"Wrong status code, want 200, got %d",
				resp.StatusCode,
			)
			if resp.StatusCode >= 500 {
				retriable = true
			}
		}
		res.Duration = time.Since(now)
		responseChan <- signal{
			Response: res,
		}
	}()

	select {
	case <-ctx.Done():
		res.Err = ctx.Err()
		return res, false
	case resp := <-responseChan:
		if resp.SigErr != nil {
			return Response{}, true
		} else if retriable {
			return Response{}, true
		}
		return resp.Response, false
	}
}

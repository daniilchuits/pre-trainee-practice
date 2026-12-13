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
		SigErr    error
		retriable bool
	}

	if client == nil {
		client = http.DefaultClient
	}

	result := res

	responseChan := make(chan signal, 1)

	go func() {

		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodGet,
			url,
			nil,
		)
		if err != nil {
			result.Err = err
			result.Duration = time.Since(now)
			responseChan <- signal{
				Response: result,
				SigErr:   err,
			}
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			result.Err = err
			result.Duration = time.Since(now)
			responseChan <- signal{
				Response: result,
				SigErr:   err,
			}
			return
		}
		defer resp.Body.Close()

		result.Status = resp.StatusCode
		sig := signal{
			Response: result,
		}
		if resp.StatusCode != 200 {
			sig.Response.Err = fmt.Errorf(
				"Wrong status code, want 200, got %d",
				resp.StatusCode,
			)
			if resp.StatusCode >= 500 {
				sig.retriable = true
			}
		}
		sig.Response.Duration = time.Since(now)
		responseChan <- sig
	}()

	select {
	case <-ctx.Done():
		res.Err = ctx.Err()
		return res, false
	case resp := <-responseChan:
		if resp.SigErr != nil {
			return resp.Response, true
		} else if resp.retriable {
			return Response{}, true
		}
		return resp.Response, false
	}
}

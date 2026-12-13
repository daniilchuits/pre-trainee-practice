package throttle

import (
	"context"
	"net/http"
	"time"
)

func Do(
	ctx context.Context,
	client *http.Client,
	url string,
	n int,
	perSec int,
	maxRetries int,
) []Response {

	var responses []Response
	respsChan := make(chan Response, 1)
	done := make(chan struct{}, 1)
	unlimitted := false

	switch {
	case perSec < 0:
		perSec = 0
		unlimitted = true
	case perSec < 1:
		perSec = 1
	}

	go func() {

		if unlimitted {

			resp, ok := singleRequest(
				ctx,
				client,
				url,
				n,
				maxRetries,
			)
			for ok {
				n++
				resp, ok = singleRequest(
					ctx,
					client,
					url,
					n,
					maxRetries,
				)
				if !ok {
					respsChan <- resp
					close(respsChan)
					done <- struct{}{}
				}
			}
			if !ok {
				respsChan <- resp
				close(respsChan)
				done <- struct{}{}
			}
		} else {

			ticker := time.NewTicker(time.Duration(perSec) * time.Second)
			defer ticker.Stop()

			for range ticker.C {
				resp, ok := singleRequest(
					ctx,
					client,
					url,
					n,
					maxRetries,
				)
				for ok {
					n++
					resp, ok := singleRequest(
						ctx,
						client,
						url,
						n,
						maxRetries,
					)
					if !ok {
						respsChan <- resp
						close(respsChan)
						done <- struct{}{}
					}
				}
				if !ok {
					respsChan <- resp
					close(respsChan)
					done <- struct{}{}
				}
			}
		}
	}()

	select {
	case <-ctx.Done():
		close(respsChan)
		for r := range respsChan {
			responses = append(responses, r)
		}
		return responses
	case <-done:
		for r := range respsChan {
			responses = append(responses, r)
		}
		return responses
	}
	// code won't understand if the context was
	// canceled or the func ended ok
}

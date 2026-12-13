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
	retries int,
) []Response {

	var responses []Response
	respsChan := make(chan Response, 1)
	done := make(chan struct{})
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
				retries,
			)
			for ok {
				n++
				resp, ok = singleRequest(
					ctx,
					client,
					url,
					n,
					retries,
				)
				if !ok {
					respsChan <- resp
					done <- struct{}{}
				}
			}
			if !ok {
				respsChan <- resp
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
					retries,
				)
				for ok {
					n++
					resp, ok := singleRequest(
						ctx,
						client,
						url,
						n,
						retries,
					)
					if !ok {
						respsChan <- resp
						done <- struct{}{}
					}
				}
				if !ok {
					respsChan <- resp
					done <- struct{}{}
				}
			}
		}
	}()

	select {
	case <-ctx.Done():
		return responses
	case <-done:
		return responses
	}
	// code won't understand if the context was
	// canceled or the func ended ok
}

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
	unlimitted := false

	switch {
	case perSec < 0:
		perSec = 0
		unlimitted = true
	case perSec < 1:
		perSec = 1
	}

	go func() {
		defer close(respsChan)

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
					return
				}
			}
			if !ok {
				respsChan <- resp
				return
			}
		} else {

			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()

			for {
				select {
				case <-ticker.C:
				case <-ctx.Done():
					return
				}
				resp, ok := singleRequest(
					ctx,
					client,
					url,
					n,
					maxRetries,
				)
				for ok {
					n++
					if n >= maxRetries {
						return
					}
					resp, ok := singleRequest(
						ctx,
						client,
						url,
						n,
						maxRetries,
					)
					if !ok {
						respsChan <- resp
						return
					}
				}
				if !ok {
					respsChan <- resp
					return
				}
			}
		}
	}()

	for r := range respsChan {
		responses = append(responses, r)
	}

	return responses
	// code won't understand if the context was
	// canceled or the func ended ok
}

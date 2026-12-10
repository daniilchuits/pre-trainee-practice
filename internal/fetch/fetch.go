package fetch

import (
	"context"
	"net/http"
	"sync"
)

func Fetch(ctx context.Context, client *http.Client, urls []string, limit int) []Result {

	if urls == nil {
		return nil
	}

	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)
	results := make([]Result, len(urls))

	if client == nil {
		client = http.DefaultClient
	}

	var wg sync.WaitGroup

	for i := range urls {

		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			res := processUrl(
				ctx,
				client,
				urls[i],
				sem,
			)

			results[i] = res
		}(i)
	}

	wg.Wait()
	return results
}

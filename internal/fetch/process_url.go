package fetch

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

func processUrl(
	ctx context.Context,
	client *http.Client,
	url string,
	sem <-chan struct{},
	wg *sync.WaitGroup,
) Result {

	defer func() {
		wg.Done()
		<-sem
	}()

	now := time.Now()

	res := Result{
		URL: url,
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		res.Duration = time.Since(now) + time.Millisecond
		res.Err = err
		return res
	}

	resp, err := client.Do(req)
	if err != nil {
		res.Duration = time.Since(now)
		res.Err = err
		return res
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		res.Duration = time.Since(now)
		res.Err = err
		return res
	}

	res.Title = extractTitle(b)
	res.Status = resp.StatusCode
	res.Duration = time.Since(now)
	return res
}

package fetch

import (
	"context"
	"io"
	"net/http"
	"time"
)

func processUrl(
	ctx context.Context,
	client *http.Client,
	url string,
	sem <-chan struct{},
) Result {

	defer func() {
		<-sem
	}()

	now := time.Now()

	if url == "" {
		return Result{}
	}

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
		res.Duration = time.Since(now) + time.Millisecond
		res.Err = err
		return res
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		res.Duration = time.Since(now) + time.Millisecond
		res.Err = err
		return res
	}

	res.Title = extractTitle(b)
	res.Status = resp.StatusCode
	res.Duration = time.Since(now)
	return res
}

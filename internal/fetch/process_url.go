package fetch

import (
	"context"
	"net/http"
	"strings"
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

	res := Result{
		URL:   url,
		Title: urlTitle(url),
	}

	now := time.Now()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		res.Duration = time.Since(now)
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

	res.Status = resp.StatusCode
	res.Duration = time.Since(now)
	return res
}

func urlTitle(url string) string {
	if ok := strings.HasPrefix(url, "/"); ok {
		return strings.TrimPrefix(url, "/")
	}
	return ""
}

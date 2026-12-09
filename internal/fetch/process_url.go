package fetch

import (
	"context"
	"errors"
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

	now := time.Now()

	title, err := urlTitle(url)
	if err != nil {
		return Result{
			URL:      url,
			Duration: time.Since(now),
			Err:      err,
		}
	}

	res := Result{
		URL:   url,
		Title: title,
	}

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

func urlTitle(url string) (string, error) {
	if ok := strings.HasPrefix(url, "/"); ok {
		return strings.TrimPrefix(url, "/"), nil
	}
	return "", errors.New("The url is bad, no '/' at the first element")
}

package fetch

import (
	"context"
	"net/http"
)

func Fetch(ctx context.Context, client *http.Client, urls []string, limit int) []Result {

	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)
	res := make([]Result, 0, len(urls))
}

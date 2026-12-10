package pool

import (
	"context"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/accesslog"
)

func ProcessOneFile(
	ctx context.Context,
	job Job,
) (*FileResult, error) {

	const topN = 5

	var result = FileResult{
		JobID: job.ID,
		Path:  job.Path,
	}
	now := time.Now()

	resCh := make(chan FileResult, 1)

	go func() {
		text, err := readFile(job)
		if err != nil {

			result.Err = err
			result.Elapsed = time.Since(now)

			resCh <- result
			return
		}
		sum := accesslog.Summarize(text, topN)

		result.Parsed = sum.Parsed
		result.Skipped = sum.Skipped
		result.Elapsed = time.Since(now)
		resCh <- result
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-resCh:
		return &res, nil
	}
}

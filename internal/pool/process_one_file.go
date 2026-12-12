package pool

import (
	"context"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/accesslog"
)

func Do(
	ctx context.Context,
	workerID int,
	jobsCh <-chan Job,
) ([]FileResult, error) {

	var (
		results []FileResult
		count   int
	)
	for job := range jobsCh {

		count++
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

			result.WorkerID = workerID
			result.Parsed = sum.Parsed
			result.Skipped = sum.Skipped
			result.ByStatus = sum.ByStatus
			result.TopPath = sum.TopPaths
			result.Elapsed = time.Since(now)
			resCh <- result
		}()
		for range count {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case r := <-resCh:
				results = append(results, r)
			}
		}
	}
	return results, nil
}

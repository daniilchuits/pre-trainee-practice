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
	)
	const topN = 5

	for job := range jobsCh {

		select {
		case <-ctx.Done():
			return results, ctx.Err()
		case job, ok := <-jobsCh:
			if !ok {
				return results, nil
			}

			if err := ctx.Err(); err != nil {
				return results, err
			}

			var result = FileResult{
				JobID: job.ID,
				Path:  job.Path,
			}
			now := time.Now()

			text, err := readFile(job)
			if err != nil {
				result.Err = err
				result.Elapsed = time.Since(now)
				results = append(results, result)
				continue
			}
			sum := accesslog.Summarize(text, topN)

			result.WorkerID = workerID
			result.Parsed = sum.Parsed
			result.Skipped = sum.Skipped
			result.ByStatus = sum.ByStatus
			result.TopPath = sum.TopPaths
			result.Elapsed = time.Since(now)

			results = append(results, result)
		}

		var result = FileResult{
			JobID: job.ID,
			Path:  job.Path,
		}
		now := time.Now()

		text, err := readFile(job)
		if err != nil {
			result.Err = err
			result.Elapsed = time.Since(now)
			results = append(results, result)
			continue
		}
		sum := accesslog.Summarize(text, topN)

		result.WorkerID = workerID
		result.Parsed = sum.Parsed
		result.Skipped = sum.Skipped
		result.ByStatus = sum.ByStatus
		result.TopPath = sum.TopPaths
		result.Elapsed = time.Since(now)

		results = append(results, result)
	}
	return results, nil
}

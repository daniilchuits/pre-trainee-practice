package pool

import (
	"context"
	"log"
	"os"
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

	for {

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
			wd, _ := os.Getwd()
			log.Println("Path:", job.Path)
			log.Println("WD:", wd)

			var result = FileResult{
				JobID: job.ID,
				Path:  job.Path,
			}
			now := time.Now()

			text, err := readFile(ctx, job)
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
	}
}

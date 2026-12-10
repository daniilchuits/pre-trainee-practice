package pool

import (
	"context"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/accesslog"
)

func ProcessOneFile(
	ctx context.Context,
	job Job,
) FileResult {

	const topN = 5

	var result = FileResult{
		JobID: job.ID,
		Path:  job.Path,
	}
	now := time.Now()

	text, err := readFile(job)
	if err != nil {
		result.Err = err
		result.Elapsed = time.Since(now)
		return result
	}
	sum := accesslog.Summarize(text, topN)

	result.Parsed = sum.Parsed
	result.Skipped = sum.Skipped
	result.Elapsed = time.Since(now)
	return result
}

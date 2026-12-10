package pool

import (
	"context"
)

func Run(
	ctx context.Context,
	workers int,
	jobs []Job,
) (Aggregate, []FileResult) {

	if workers < 1 {
		workers = 1
	}

	jobsChan := make(chan Job)

	for i := range jobs {
		jobsChan <- jobs[i]
	}
}

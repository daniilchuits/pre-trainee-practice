package pool

import (
	"context"
	"sync"
)

func Run(
	ctx context.Context,
	workers int,
	jobs []Job,
) (Aggregate, []FileResult) {

	if workers < 1 {
		workers = 1
	}

	jobsChan := make(chan Job, len(jobs))
	var wg sync.WaitGroup

	for i := 1; i <= workers; i++ {
		// use waitGroup in workers
	}

	for i := range jobs {
		jobsChan <- jobs[i]
	}
}

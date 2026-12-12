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
	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		fileResults []FileResult
	)

	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results, err := Do(ctx, i, jobsChan)
			if err != nil {
				panic(err)
			}
			mu.Lock()
			defer mu.Unlock()
			fileResults = append(fileResults, results...)
		}(i)
	}

	for i := range jobs {
		jobsChan <- jobs[i]
	}
	close(jobsChan)
	wg.Wait()

	aggregate := aggregateResults(ctx, fileResults)
	return aggregate, fileResults
}

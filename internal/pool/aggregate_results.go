package pool

import (
	"context"
	"sort"

	"github.com/daniilchuits/pre-trainee-practice/internal/accesslog"
)

func aggregateResults(
	ctx context.Context,
	results []FileResult,
) Aggregate {

	aggCh := make(chan Aggregate, 1)

	go func() {
		var (
			topN     int = 5
			parsed   int
			skipped  int
			allPaths []accesslog.PathCount
		)
		byStatus := make(map[int]int)
		perWorker := make(map[int]int)

		for _, result := range results {

			if result.Err == nil {
				parsed++
				for k, v := range result.ByStatus {
					byStatus[k] += v
				}
				for _, currPath := range result.TopPath {
					found := false
					for i := range allPaths {
						if allPaths[i].Path == currPath.Path {
							allPaths[i].Count += currPath.Count
							found = true
							break
						}
					}
					if !found {
						allPaths = append(allPaths, currPath)
					}
				}
				for worker, files := range result.ByStatus {
					perWorker[worker] += files
				}
			} else {
				skipped++
			}
		}

		sort.Slice(allPaths, func(i, j int) bool {
			if allPaths[i].Count > allPaths[j].Count {
				return true
			}
			if allPaths[i].Count == allPaths[j].Count {
				if allPaths[i].Path > allPaths[j].Path {
					return true
				}
			}
			return false
		})
		topN = min(topN, len(allPaths))
		topPath := allPaths[:topN]

		aggCh <- Aggregate{
			Files:     len(results),
			Parsed:    parsed,
			Skipped:   skipped,
			ByStatus:  byStatus,
			TopPaths:  topPath,
			PerWorker: perWorker,
		}
	}()

	select {
	case <-ctx.Done():
		return Aggregate{}
	case a := <-aggCh:
		return a
	}
}

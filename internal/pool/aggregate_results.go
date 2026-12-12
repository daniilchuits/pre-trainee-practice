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
				for _, alreadyInAllPath := range allPaths {
					if alreadyInAllPath.Path == currPath.Path {
						alreadyInAllPath.Count += currPath.Count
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
	topPath := allPaths[:topN]

	return Aggregate{
		Files:     len(results),
		Parsed:    parsed,
		Skipped:   skipped,
		ByStatus:  byStatus,
		TopPaths:  topPath,
		PerWorker: perWorker,
	}
}

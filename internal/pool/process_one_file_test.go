package pool

import (
	"context"
	"testing"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/accesslog"
)

func TestProcessOneFile(t *testing.T) {

	const workerID = 1
	jobsCh := make(chan Job, 1)
	jobsCh <- jobs[0]
	close(jobsCh)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	results, err := Do(
		ctx,
		workerID,
		jobsCh,
	)

	expRes := FileResult{
		JobID:    jobs[0].ID,
		WorkerID: workerID,
		Path:     jobs[0].Path,
		Parsed:   5,
		Skipped:  2,
		TopPath: []accesslog.PathCount{
			{
				Path: "/api/books", Count: 3,
			},
			{
				Path: "/health", Count: 1,
			},
			{
				Path: "/api/orders", Count: 1,
			},
		},
	}

	if err != nil {
		t.Fatalf("Error should be nil, got: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Unexpected len(results), got: %d", len(results))
	}

	got := results[0]

	if got.JobID != expRes.JobID {
		t.Fatalf(
			"Unexpected job id, must be %d, got %d",
			expRes.JobID, got.JobID,
		)
	}
	if got.WorkerID != expRes.WorkerID {
		t.Fatalf(
			"Unexpected worker id, must be %d, got %d",
			expRes.WorkerID, got.WorkerID,
		)
	}
	if got.Path != expRes.Path {
		t.Errorf(
			"Unexpected path, must be %s, got %s",
			expRes.Path, got.Path,
		)
	}
	if got.Parsed != expRes.Parsed {
		t.Errorf(
			"Unexpected parsed, must be %d, got %d",
			expRes.Parsed, got.Parsed,
		)
	}
	if got.Skipped != expRes.Skipped {
		t.Errorf(
			"Unexpected skipped, must be %d, got %d",
			expRes.Skipped, got.Skipped,
		)
	}

	if len(got.TopPath) != len(expRes.TopPath) {
		t.Errorf(
			"Unexpected len of topPaths, must be %d, got %d",
			len(expRes.Path), len(got.TopPath),
		)
	}
	for _, expPath := range expRes.TopPath {
		found := false
		for _, gotPath := range got.TopPath {
			if gotPath.Path == expPath.Path && gotPath.Count == expPath.Count {
				found = true
				break
			}
		}
		if !found {
			t.Errorf(
				"Path is not found in got.TopPath or count is unexpected. Path: %s",
				expPath.Path,
			)
		}
	}

}

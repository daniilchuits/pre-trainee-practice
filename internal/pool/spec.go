package pool

import (
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/accesslog"
)

type Job struct {
	ID   int
	Path string
}

type FileResult struct {
	JobID    int
	WorkerID int
	Path     string
	Parsed   int
	Skipped  int
	Err      error
	Elapsed  time.Duration
	ByStatus map[int]int
	TopPath  []accesslog.PathCount
}

type Aggregate struct {
	Files    int
	Parsed   int
	Skipped  int
	ByStatus map[int]int
	TopPaths []accesslog.PathCount // top 5, same tie-break as Stage 2
	// up to N, count desc, path asc on ties
	PerWorker map[int]int // worker id -> jobs completed
}

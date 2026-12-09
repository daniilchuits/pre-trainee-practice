package fetch

import (
	"time"
)

type Result struct {
	URL      string
	Status   int    // 0 if no response
	Title    string // first <title>...</title>, trimmed, optional empty
	Duration time.Duration
	Err      error
}

type Stats struct {
	Total      int
	OK         int
	Failed     int
	Average    time.Duration // of successful requests only; 0 if none
	FastestURL string
	SlowestURL string
}

func Summarize(results []Result) Stats

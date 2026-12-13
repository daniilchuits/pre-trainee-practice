package throttle

import (
	"time"
)

type Response struct {
	ID        int
	Status    int
	Attempts  int
	Duration  time.Duration
	StartedAt time.Time
	Err       error
}

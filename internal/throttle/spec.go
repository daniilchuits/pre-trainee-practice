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

// `func Do(
// 	ctx context.Context,
// 	client *http.Client,
// 	url string,
// 	n int,
// 	perSec int,
// 	retries int,
// ) []Response {

// }

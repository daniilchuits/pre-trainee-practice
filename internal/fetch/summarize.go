package fetch

import "time"

func Summarize(results []Result) Stats {

	var (
		ok          int
		failed      int
		sumDuration time.Duration

		fastestUrl      string
		slowestUrl      string
		fastestDuration time.Duration
		slowestDuration time.Duration
	)

	for i := range results {
		if results[i].Err == nil {
			ok++
			sumDuration += results[i].Duration
			if results[i].Duration > slowestDuration {
				slowestUrl = results[i].URL
				slowestDuration = results[i].Duration
			}
			if results[i].Duration < fastestDuration {
				fastestUrl = results[i].URL
				fastestDuration = results[i].Duration
			}
		} else {
			failed++
		}
	}

	return Stats{
		Total:      len(results),
		OK:         ok,
		Failed:     failed,
		Average:    sumDuration / time.Duration(ok),
		FastestURL: fastestUrl,
		SlowestURL: slowestUrl,
	}
}

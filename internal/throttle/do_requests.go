package throttle

// func Do(
// 	ctx context.Context,
// 	client *http.Client,
// 	url string,
// 	n int,
// 	perSec int,
// 	retries int,
// ) []Response {

// 	var responses []Response
// 	respsChan := make(chan Response, 1)
// 	done := make(chan struct{})

// 	select {
// 	case <-ctx.Done():
// 		return responses
// 	case <-done:
// 		return responses
// 	}
// 	// code won't understand if the context was
// 	// canceled or the func ended ok
// }

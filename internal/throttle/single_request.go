package throttle

import (
	"context"
	"net/http"
)

func singleRequest(
	ctx context.Context,
	client *http.Client,
	url string,
) Response {

}

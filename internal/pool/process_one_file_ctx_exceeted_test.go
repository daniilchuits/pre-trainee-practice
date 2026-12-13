package pool

import (
	"context"
	"testing"
)

func TestProcessOneFileCtxExceeted(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	const workerID = 1

	_, err := Do(ctx, workerID, nil)
	var expErr error = context.Canceled

	if err != expErr {
		t.Fatalf("Unexpected error, want %v, got %v", expErr, err)
	}
}

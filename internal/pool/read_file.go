package pool

import (
	"context"
	"os"
)

func readFile(ctx context.Context, job Job) (string, error) {

	if err := ctx.Err(); err != nil {
		return "", err
	}

	b, err := os.ReadFile(job.Path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

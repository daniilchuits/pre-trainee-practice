package pool

import "os"

func readFile(job Job) (string, error) {

	b, err := os.ReadFile(job.Path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

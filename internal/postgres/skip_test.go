package postgres

import (
	"os"
	"testing"
)

func requireDatabaseURL(t *testing.T) {

	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("'DATABASE_URL' environment is not set")
	}
}

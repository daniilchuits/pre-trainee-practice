package postgres

import (
	"os"
	"testing"
)

func requireDatabaseURL(t *testing.T) {
	t.Helper() // shows from where this func was called

	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("'DATABASE_URL' environment is not set")
	}
}

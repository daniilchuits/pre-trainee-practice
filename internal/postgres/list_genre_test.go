package postgres

import (
	"context"
	"os"
	"testing"
)

func TestListGenre(t *testing.T) {

	requireDatabaseURL(t)

	bookManager, err := NewBookRepositoryManager(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer bookManager.Close()

	const (
		genre  = "mystery"
		expLen = 2
	)

	books, err := bookManager.List(
		context.Background(),
		genre,
	)
	if err != nil {
		t.Fatalf(
			"Unexpected error, want nil, got %v",
			err,
		)
	}

	if len(books) != expLen {
		t.Errorf(
			"Unexpected len of list, want %d, got %d",
			expLen, len(books),
		)
	}
}

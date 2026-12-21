package postgres

import (
	"context"
	"testing"
)

func TestListGenre(t *testing.T) {

	requireDatabaseURL(t)

	bookManager, err := NewBookRepositoryManagerGetUpdate()
	if err != nil {
		t.Fatal(err)
	}
	defer bookManager.Close()

	const (
		expLen = 2
		genre  = "mystery"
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

package postgres

import (
	"context"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func TestListGenre(t *testing.T) {

	requireDatabaseURL(t)

	bookManager, err := NewBookRepositoryManager()
	if err != nil {
		t.Fatal(err)
	}
	defer bookManager.Close()

	const (
		expLen = 2
	)
	rules := httpapi.ListReq{
		Genre: "mystery",
	}

	books, err := bookManager.List(
		context.Background(),
		rules,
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

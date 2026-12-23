package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestDeleteBook(t *testing.T) {

	requireDatabaseURL(t)

	manager, err := NewBookRepositoryManagerChange()
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	testcases := []struct {
		name string
		id   int

		expBookID int
		expErr    error
	}{
		{
			"Ctx background", 1, 1, nil,
		},
		{
			"Ctx with timeout", 2, 2, nil,
		},
		{
			"Ctx canceled", 3, 0, store.ErrNotFound,
		},
		{
			"Same book", 1, 1, store.ErrNotFound,
		},
	}

	for _, tt := range testcases {
		ctx := context.Background()
		var cancel context.CancelFunc
		switch tt.name {
		case "Ctx with timeout":
			ctx, cancel = context.WithTimeout(
				context.Background(),
				3*time.Second,
			)
			defer cancel()
		case "Ctx canceled":
			ctx, cancel = context.WithCancel(
				context.Background(),
			)
			cancel()
		}

		book, err := manager.Delete(ctx, tt.id)
		if err != nil {
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
		}
		if book.ID != tt.expBookID {
			t.Errorf(
				"Unexpected book.ID, want %d, got %d",
				tt.expBookID, book.ID,
			)
		}
	}
}

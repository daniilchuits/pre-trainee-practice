package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestGetBook4(t *testing.T) {

	requireDatabaseURL(t)

	manager, err := NewBookRepositoryManager(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	testcases := []struct {
		name string
	}{
		{
			"Ctx background",
		},
		{
			"Ctx with timeout",
		},
	}
	const id = 4
	expBook := store.Book{
		Title: "Emma",
		Stock: 4,
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {

			ctx := context.Background()
			if tt.name == "Ctx with timeout" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(
					ctx, 3*time.Second,
				)
				defer cancel()
			}

			got, err := manager.Get(ctx, id)
			if err != nil {
				t.Fatalf("Error getting book: %v", err)
			}

			if got.Title != expBook.Title {
				t.Errorf("Unecxpected title, want %s, got %s", expBook.Title, got.Title)
			}
			if got.Stock != expBook.Stock {
				t.Errorf("Unexpected stock, want %d, got %d", expBook.Stock, got.Stock)
			}
		})
	}
}

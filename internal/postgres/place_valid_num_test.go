package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestPlaceValidNum(t *testing.T) {

	requireDatabaseURL(t)

	orderManager, err := NewOrderRepositoryManager(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer orderManager.Close()

	bookManager, err := NewBookRepositoryManager(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer bookManager.Close()

	testcases := []struct {
		name       string
		customerID int
		items      []store.ItemInput

		expErrPlace error
		expErrGet   error
	}{
		{
			name:       "ok order",
			customerID: 2,
			items: []store.ItemInput{
				{
					BookID: 4,
					Qty:    1,
				},
			},
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orderManager.Place(
				context.Background(),
				tt.customerID,
				tt.items,
			)

			if !errors.Is(err, tt.expErrPlace) {
				t.Fatalf(
					"Unexpected error place, want %v, got %v",
					tt.expErrPlace, err,
				)
			}
			if got <= 0 {
				t.Fatalf(
					"Unexpected orderID, got %d", got,
				)
			}

			for _, item := range tt.items {

				book, err := bookManager.Get(
					context.Background(),
					item.BookID,
				)

				if errors.Is(err, tt.expErrGet) {
					t.Fatalf(
						"Unexpected error get, want %v, got %v",
						tt.expErrGet, err,
					)
				}
				if book.Stock < 0 {
					t.Fatalf(
						"Current book %d stock is < 0, curr_book_stock=%d",
						book.ID, book.Stock,
					)
				}
			}
		})
	}
}

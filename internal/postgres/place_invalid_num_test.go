package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestPlaceInvalidNum(t *testing.T) {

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

		expErr error
	}{
		{
			name:       "invalid qty",
			customerID: 1,
			items: []store.ItemInput{
				{
					BookID: 4,
					Qty:    99,
				},
			},

			expErr: store.ErrUnavailable,
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			orderID, err := orderManager.Place(
				context.Background(),
				tt.customerID,
				tt.items,
			)
			if errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
			if orderID <= 0 {
				t.Errorf(
					"Unexpected orderID, want id > 0, got %d",
					orderID,
				)
			}
		})
	}
}

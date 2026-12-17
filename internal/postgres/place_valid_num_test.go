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

	manager, err := NewOrderRepositoryManager(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	testcases := []struct {
		name       string
		customerID int
		items      []store.ItemInput

		expErr error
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
			got, err := manager.Place(
				context.Background(),
				tt.customerID,
				tt.items,
			)

			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
			if got <= 0 {
				t.Fatalf(
					"Unexpected orderID, got %d", got,
				)
			}
		})
	}
}

package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestPlaceEmptyItems(t *testing.T) {

	requireDatabaseURL(t)

	orderManager, err := NewOrderRepositoryManager(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer orderManager.Close()

	tt := struct {
		customerID int
		items      []store.ItemInput

		expErr     error
		expOrderID int
	}{
		customerID: 1,
		items:      []store.ItemInput{},

		expErr: store.ErrInvalid,
	}

	got, err := orderManager.Place(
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

	if got != tt.expOrderID {
		t.Errorf(
			"Unexpected orderID, want zero value, got %d",
			got,
		)
	}
}

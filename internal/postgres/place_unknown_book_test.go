package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestPlaceUnknownBook(t *testing.T) {

	requireDatabaseURL(t)

	orderManager, err := NewOrderRepositoryManagerPlace()
	if err != nil {
		t.Fatal(err)
	}
	defer orderManager.Close()

	bookManager, err := NewBookRepositoryManagerGetUpdate()
	if err != nil {
		t.Fatal(err)
	}
	defer bookManager.Close()

	const (
		unknownBookID = 10
		customerID    = 1

		expOrderID = 0
	)

	_, err = bookManager.Get(
		context.Background(),
		unknownBookID,
	)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf(
			"Unexpected error, want %v, got %v",
			store.ErrNotFound, err,
		)
	}

	items := []store.ItemInput{
		{
			BookID: 1,
			Qty:    1,
		},
		{
			BookID: unknownBookID,
			Qty:    1,
		},
	}

	orderID, err := orderManager.Place(
		context.Background(),
		customerID,
		items,
	)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf(
			"Unexpected error, want %v, got %v",
			store.ErrNotFound, err,
		)
	}

	if orderID != expOrderID {
		t.Errorf(
			"Unexpected orderID, want %d, got %d",
			expOrderID, orderID,
		)
	}

	// check if the book was not inserted somehow
	_, err = bookManager.Get(
		context.Background(),
		unknownBookID,
	)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf(
			"Unexpected error, want %v, got %v",
			store.ErrNotFound, err,
		)
	}
}

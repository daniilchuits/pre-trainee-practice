package postgres

import "github.com/daniilchuits/pre-trainee-practice/internal/store"

func validateItems(items []store.ItemInput) error {

	if len(items) == 0 {
		return store.ErrInvalid
	}
	return nil
}

func validateItemQty(qty int) error {
	if qty < 1 {
		return store.ErrInvalid
	}
	return nil
}

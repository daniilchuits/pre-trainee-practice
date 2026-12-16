package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (manager *orderRepositoryManager) checkUpdateItemExistenceQty(
	ctx context.Context,
	item store.ItemInput,
) (int, error) {

	query := `
		SELECT stock FROM books WHERE id=$1 FOR UPDATE
	`

	var currStock int
	err := manager.tx.QueryRowContext(
		ctx,
		query,
		item.BookID,
	).Scan(
		&currStock,
	)
	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("Error %w", store.ErrNotFound)
		}
		return 0, err
	}
	if currStock < item.Qty {
		return 0, fmt.Errorf(
			"Error: curr stock of %d is %d, would like to buy %d %w",
			item.BookID, currStock, item.Qty, store.ErrUnavailable,
		)
	}

	query = `
		UPDATE books
		SET stock=stock-$1
		WHERE id=$2
		RETURNING price_cents
	`

	var priceCents int
	if err = manager.tx.QueryRowContext(
		ctx,
		query,
		item.Qty,
		item.BookID,
	).Scan(
		&priceCents,
	); err != nil {
		return 0, fmt.Errorf(
			"Error updating item %d: %w",
			item.BookID, err,
		)
	}

	return priceCents, nil
}

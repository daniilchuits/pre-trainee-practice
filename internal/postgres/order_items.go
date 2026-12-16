package postgres

import (
	"context"
	"fmt"
)

func (manager *orderRepositoryManager) insertIntoOrderItems(
	ctx context.Context,
	orderID int,
	bookID int,
	qty int,
	unitPriceCents int,
) error {

	query := `
		INSERT INTO order_items (order_id,book_id, qty,unit_price_cents) VALUES
		($1,$2,$3,$4)
	`

	if _, err := manager.tx.ExecContext(
		ctx,
		query,
		orderID,
		bookID,
		qty,
		unitPriceCents,
	); err != nil {
		return fmt.Errorf(
			"Error inserting to 'order_items': %w",
			err,
		)
	}
	return nil
}

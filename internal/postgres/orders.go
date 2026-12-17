package postgres

import (
	"context"
	"fmt"
	"time"
)

func (manager *orderRepositoryManager) insertIntoOrders(
	ctx context.Context,
	customerID int,
) (int, error) {

	query := `
		INSERT INTO orders (customer_id, created_at) VALUES
		($1,$2)
		RETURNING id
	`

	var orderID int
	if _, err := manager.tx.ExecContext(
		ctx, query, customerID, time.Now(),
	); err != nil {
		return 0, fmt.Errorf(
			"Error inserting into orders: %w",
			err,
		)
	}
	return orderID, nil
}

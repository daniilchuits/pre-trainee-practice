package postgres

import (
	"context"
	"fmt"
)

func (manager *orderRepositoryManager) checkCustomerExistence(
	ctx context.Context,
	customerID int,
) error {

	var exists bool
	query := `
		SELECT EXIST (
			SELECT 1 FROM customers WHERE id=$1
		);
	`
	if err := manager.tx.QueryRowContext(
		ctx,
		query,
		customerID,
	).Scan(
		&exists,
	); err != nil {
		return fmt.Errorf(
			"Error checking existence of customer %w",
			err,
		)
	}
	if !exists {
		return fmt.Errorf(
			"Customer %d doesn't exist",
			customerID,
		)
	}
	return nil
}

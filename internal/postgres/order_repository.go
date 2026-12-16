package postgres

import (
	"context"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (manager *orderRepositoryManager) Place(
	ctx context.Context,
	customerID int,
	items []store.ItemInput,
) (orderID int, err error) {

	tx, err := manager.repo.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf(
			"Error starting transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	var exists bool
	query := `
		SELECT EXIST (SELECT 1 FROM customers WHERE id=$1)
	`
	if err = tx.QueryRowContext(
		ctx,
		query,
		customerID,
	).Scan(
		&exists,
	); err != nil {
		return 0, fmt.Errorf(
			"Error checking existence of customer %w",
			err,
		)
	}
	if !exists {
		return 0, fmt.Errorf(
			"Customer %d doesn't exist",
			customerID,
		)
	}

	//

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf(
			"Error commiting transaction %w",
			err,
		)
	}
	return
}

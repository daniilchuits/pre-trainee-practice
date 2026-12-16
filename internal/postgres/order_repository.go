package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (manager *orderRepositoryManager) Place(
	ctx context.Context,
	customerID int,
	items []store.ItemInput,
) (orderID int, err error) {

	if err = manager.newTx(ctx); err != nil {
		return 0, err
	}
	defer manager.tx.Rollback()

	//

	if err = manager.checkCustomerExistence(
		ctx,
		customerID,
	); err != nil {
		return 0, err
	}

	//

	for _, item := range items {
		err = manager.checkUpdateItemExistenceQty(
			ctx,
			item,
		)
		if err != nil {
			return 0, err
		}
	}

	//

	if err = manager.tx.Commit(); err != nil {
		return 0, fmt.Errorf(
			"Error commiting transaction %w",
			err,
		)
	}
	return
}

//

func (manager *orderRepositoryManager) checkCustomerExistence(
	ctx context.Context,
	customerID int,
) error {

	var exists bool
	query := `
		SELECT EXIST (SELECT 1 FROM customers WHERE id=$1) FOR UPDATE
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

func (manager *orderRepositoryManager) checkUpdateItemExistenceQty(
	ctx context.Context,
	item store.ItemInput,
) error {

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
			return fmt.Errorf("Error %w", store.ErrInvalid)
		}
		return err
	}
	if currStock < item.Qty {
		return fmt.Errorf(
			"Error: curr stock of %d is %d, would like to buy %d %w",
			item.BookID, currStock, item.Qty, store.ErrUnavailable,
		)
	}

	query = `
		UPDATE books
		SET stock=stock-$1
		WHERE id=$2
	`

	if _, err = manager.tx.ExecContext(
		ctx,
		query,
		item.Qty,
		item.BookID,
	); err != nil {
		return fmt.Errorf(
			"Error updating item %d: %w",
			item.BookID, err,
		)
	}

	return nil
}

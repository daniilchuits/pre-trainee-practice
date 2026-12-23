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

	if err = validateItems(items); err != nil {
		return 0, err
	}

	if err = manager.newTx(ctx); err != nil {
		return 0, err
	}
	defer manager.tx.Rollback()

	if err = manager.checkCustomerExistence(
		ctx,
		customerID,
	); err != nil {
		return 0, err
	}

	orderID, err = manager.insertIntoOrders(
		ctx,
		customerID,
	)
	if err != nil {
		return 0, err
	}

	for _, item := range items {

		if err = validateItemQty(item.Qty); err != nil {
			return 0, err
		}

		price, err := manager.checkUpdateItemExistenceQty(
			ctx,
			item,
		)
		if err != nil {
			return 0, err
		}

		if err = manager.insertIntoOrderItems(
			ctx,
			orderID,
			item.BookID,
			item.Qty,
			price,
		); err != nil {
			return 0, err
		}
	}

	if err = manager.tx.Commit(); err != nil {
		return 0, fmt.Errorf(
			"Error commiting transaction %w",
			err,
		)
	}
	return
}

func (manager *orderRepositoryManager) Readyz(ctx context.Context) error {
	return manager.repo.PingContext(ctx)
}

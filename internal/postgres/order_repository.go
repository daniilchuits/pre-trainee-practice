package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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

	//

	if err = manager.checkCustomerExistence(
		ctx,
		customerID,
	); err != nil {
		return 0, err
	}

	//

	orderID, err = manager.insertIntoOrders(
		ctx,
		customerID,
	)
	if err != nil {
		return 0, err
	}

	//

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

//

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

//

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

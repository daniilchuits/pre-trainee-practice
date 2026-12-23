package httpapi

import (
	"context"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (in *inMemoryOrders) PostOrder(
	ctx context.Context,
	order store.Order,
) (*store.Order, error) {

	if err := validateOrder(order); err != nil {
		return nil, err
	}
	if err := in.customerExists(order.CustomerID); err != nil {
		return nil, err
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	currMaxOrderID++
	order.ID = currMaxOrderID
	order.CreatedAt = time.Now()
	in.orders = append(in.orders, order)
	return &order, nil
}

func (in *inMemoryOrders) Close() error { return nil }

func (in *inMemoryOrders) Place(
	ctx context.Context,
	customerID int,
	items []store.ItemInput,
) (orderID int, err error) {
	return 0, nil
}

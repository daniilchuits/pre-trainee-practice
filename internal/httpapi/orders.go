package httpapi

import "context"

func (in *inMemoryOrders) PostOrder(
	ctx context.Context,
	order Order,
) (*Order, error) {

	if err := order.validate(); err != nil {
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
	in.orders = append(in.orders, order)
	return &order, nil
}

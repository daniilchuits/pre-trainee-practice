package httpapi

import "context"

func (in *inMemoryBooks) PostOrder(
	ctx context.Context,
	order Order,
) (*Order, error) {

	if err := order.validate(); err != nil {
		return nil, err
	}
	if err := in.customerExists(order.CustomerID); err != nil {
		return nil, err
	}

}

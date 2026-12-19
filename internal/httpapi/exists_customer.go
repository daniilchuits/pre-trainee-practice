package httpapi

import "context"

func (in *inMemoryBooks) customerExists(
	ctx context.Context,
	customerID int,
) error {

	for _, customer := range in.customers {
		if customer.ID == customerID {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return nil
		}
	}
	return CustomerNotExists
}

package httpapi

func (in *inMemoryOrders) customerExists(
	customerID int,
) error {

	for _, customer := range in.customers {
		if customer.ID == customerID {
			return nil
		}
	}
	return CustomerNotExists
}

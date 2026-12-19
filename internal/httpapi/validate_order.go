package httpapi

func (o Order) validate() error {

	if o.CustomerID <= 0 {
		return NullCustomerID
	} else if o.CreatedAt.IsZero() {
		return NullCreatedAt
	}
	return nil
}

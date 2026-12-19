package httpapi

func (o Order) validate() error {

	if o.CustomerID <= 0 {
		return NullCustomerID
	}
	return nil
}

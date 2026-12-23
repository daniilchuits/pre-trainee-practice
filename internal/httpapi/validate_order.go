package httpapi

import "github.com/daniilchuits/pre-trainee-practice/internal/store"

func validateOrder(o store.Order) error {

	if o.CustomerID <= 0 {
		return NullCustomerID
	}
	return nil
}

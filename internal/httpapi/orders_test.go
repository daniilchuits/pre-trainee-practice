package httpapi

import (
	"context"
	"errors"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestPostOrder(t *testing.T) {

	inMem := NewInMemoryOrdersPostOrder()
	valOrder := store.Order{
		CustomerID: 1,
	}
	negativeCustomerIDOrder := valOrder
	negativeCustomerIDOrder.CustomerID = -2
	invalidOrder := valOrder
	invalidOrder.CustomerID = 10
	testCases := []struct {
		name  string
		order store.Order

		expErr error
	}{
		{
			name:  "ok",
			order: valOrder,
		},
		{
			name:   "negative customerID",
			order:  negativeCustomerIDOrder,
			expErr: NullCustomerID,
		},
		{
			name:   "customer not exists",
			order:  invalidOrder,
			expErr: CustomerNotExists,
		},
		{
			name:   "ctx cancelled",
			order:  valOrder,
			expErr: context.Canceled,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "ctx cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			got, err := inMem.PostOrder(ctx, tt.order)
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
			var emptyOrder store.Order
			if err == nil && *got == emptyOrder {
				t.Error(
					"Unexpected order, got zero-value struct",
				)
			}
		})
	}
}

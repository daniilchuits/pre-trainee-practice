package httpapi

import "context"

func (in *inMemoryBooks) PostOrder(
	ctx context.Context,
	order Order,
) (*Order, error) {
}

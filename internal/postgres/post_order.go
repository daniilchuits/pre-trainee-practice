package postgres

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *orderRepositoryManager) PostOrder(
	ctx context.Context,
	order store.Order,
) (*store.Order, error) {
	return nil, nil
}

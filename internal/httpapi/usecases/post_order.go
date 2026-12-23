package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *OrderRepositoryUsecase) PostOrder(
	ctx context.Context,
	order store.Order,
) (*store.Order, error) {

	return repo.repoPost.PostOrder(ctx, order)
}

package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func (repo *OrderRepositoryUsecase) PostOrder(
	ctx context.Context,
	order httpapi.Order,
) (*httpapi.Order, error) {

	return repo.repo.PostOrder(ctx, order)
}

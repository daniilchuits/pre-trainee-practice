package usecases

import (
	"context"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *BookRepositoryUsecase) ListBooks(
	ctx context.Context,
	list httpapi.ListReq,
) ([]store.Book, error) {

	books, err := repo.repoGet.List(ctx, list.Genre)
	if err != nil {
		return nil, fmt.Errorf("error getting list: %w", err)
	}

	books, err = paginateBooks(books, list.Limit, list.Offset)
	if err != nil {
		return nil, fmt.Errorf("error paginate: %w", err)
	}
	return books, nil
}

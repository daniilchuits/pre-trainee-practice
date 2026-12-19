package usecases

import (
	"context"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type ListParams struct {
	Genre  string
	Limit  int
	Offset int
}

func (repo *BookRepositoryUsecase) ListBooks(
	ctx context.Context,
	params ListParams,
) ([]store.Book, error) {

	books, err := repo.repo.List(ctx, params.Genre)
	if err != nil {
		return nil, fmt.Errorf("error getting list: %w", err)
	}

	books, err = paginateBooks(books, params.Limit, params.Offset)
	if err != nil {
		return nil, fmt.Errorf("error paginate: %w", err)
	}
	return books, nil
}

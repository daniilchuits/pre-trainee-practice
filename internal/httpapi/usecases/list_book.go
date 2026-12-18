package usecases

import (
	"context"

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
		return nil, err
	}

	books, err = paginateBooks(books, params.Limit, params.Offset)
	if err != nil {
		return nil, err
	}
	return books, nil
}

package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *BookRepositoryUsecase) OneBook(
	ctx context.Context,
	id int,
) (*store.Book, error) {

	book, err := repo.repoGet.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return &book, nil
}

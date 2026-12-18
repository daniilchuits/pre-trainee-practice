package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *BookRepositoryUsecase) PostBook(
	ctx context.Context,
	book store.Book,
) (*store.Book, error) {

	retBook, err := repo.repo.PostBook(ctx, book)
	if err != nil {
		return nil, err
	}
	return retBook, nil
}

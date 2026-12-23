package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *BookRepositoryUsecase) PostBook(
	ctx context.Context,
	book store.Book,
) (*store.Book, error) {

	return repo.repoChange.PostBook(ctx, book)
}

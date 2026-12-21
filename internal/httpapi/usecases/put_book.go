package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *BookRepositoryUsecase) PutBook(
	ctx context.Context,
	id int,
	book store.Book,
) (*store.Book, error) {

	return repo.repoChange.PutBook(ctx, id, book)
}

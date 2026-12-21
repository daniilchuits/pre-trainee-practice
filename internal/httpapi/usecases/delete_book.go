package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *BookRepositoryUsecase) DeleteBook(
	ctx context.Context,
	id int,
) (*store.Book, error) {

	return repo.repoChange.Delete(ctx, id)
}

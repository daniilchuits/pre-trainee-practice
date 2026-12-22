package handlers

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"
)

type bookRepository struct {
	repo usecases.BookRepositoryUsecase
}

func NewBookRepositoryInMemory() *bookRepository {
	return &bookRepository{
		repo: *usecases.NewBookRepositoryInMemory(),
	}
}

func NewBookRepositoryPostgres() (*bookRepository, error) {

	repo, err := usecases.NewBookRepositoryPostgres()
	if err != nil {
		return nil, err
	}
	return &bookRepository{
		repo: *repo,
	}, nil
}

func (b *bookRepository) Close() error {
	return b.repo.Close()
}

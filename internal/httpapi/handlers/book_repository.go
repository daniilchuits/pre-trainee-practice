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
	return &bookRepository{}
}

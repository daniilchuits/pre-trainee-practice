package handlers

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"
)

type bookRepository struct {
	repo usecases.BookRepositoryUsecase
}

func NewBookRepository() *bookRepository {
	return &bookRepository{
		repo: *usecases.NewBookRepository(),
	}
}

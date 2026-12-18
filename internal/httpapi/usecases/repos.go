package usecases

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type BookRepositoryUsecase struct {
	repo store.BookRepository
}

func NewBookRepository() *BookRepositoryUsecase {
	return &BookRepositoryUsecase{
		repo: httpapi.NewInMemoryBooks(),
	}
}

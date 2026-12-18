package handlers

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type bookRepository struct {
	repo store.BookRepository
}

func NewBookRepository() *bookRepository {
	return &bookRepository{
		repo: httpapi.NewInMemoryBooks(),
	}
}

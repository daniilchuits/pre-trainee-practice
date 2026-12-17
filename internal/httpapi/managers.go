package httpapi

import "github.com/daniilchuits/pre-trainee-practice/internal/store"

type inMemoryBooks struct {
	book []store.Book
}

func NewInMemoryBooks() *inMemoryBooks {
	return &inMemoryBooks{
		book: books,
	}
}

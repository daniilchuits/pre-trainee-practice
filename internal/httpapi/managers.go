package httpapi

import "github.com/daniilchuits/pre-trainee-practice/internal/store"

type inMemoryBooks struct {
	book []store.Book
}

func NewInMemoryBooks() store.BookRepository {
	return &inMemoryBooks{
		book: books,
	}
}

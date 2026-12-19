package httpapi

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type inMemoryBooks struct {
	book   []store.Book
	orders []Order
}

func NewInMemoryBooks() InMemoryBookRepository {
	return &inMemoryBooks{
		book: books,
	}
}

type InMemoryBookRepository interface {
	List(ctx context.Context, genre string) ([]store.Book, error)
	Get(ctx context.Context, id int) (store.Book, error)
	UpdateStock(ctx context.Context, id int, stock int) error
	PostBook(ctx context.Context, book store.Book) (*store.Book, error)
	PutBook(ctx context.Context, id int, book store.Book) (*store.Book, error)
	Delete(ctx context.Context, id int) (*store.Book, error)
}

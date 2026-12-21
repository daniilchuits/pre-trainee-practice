package httpapi

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type inMemoryBooks struct {
	book      []store.Book
	customers []Customer
}

type inMemoryOrders struct {
	customers []Customer
	orders    []Order
}

func NewInMemoryBooks() InMemoryBookRepository {
	return &inMemoryBooks{
		book:      books,
		customers: customers,
	}
}

func NewInMemoryOrders() InMemoryOrderRepository {
	return &inMemoryOrders{
		customers: customers,
		orders:    orders,
	}
}

type InMemoryBookRepository interface {
	List(ctx context.Context, list ListReq) ([]store.Book, error)
	Get(ctx context.Context, id int) (store.Book, error)
	UpdateStock(ctx context.Context, id int, stock int) error
	PostBook(ctx context.Context, book store.Book) (*store.Book, error)
	PutBook(ctx context.Context, id int, book store.Book) (*store.Book, error)
	Delete(ctx context.Context, id int) (*store.Book, error)
	Close() error
}

type InMemoryOrderRepository interface {
	PostOrder(ctx context.Context, order Order) (*Order, error)
}

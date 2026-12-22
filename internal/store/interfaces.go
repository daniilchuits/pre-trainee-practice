package store

import "context"

type BookRepositoryGetUpdate interface {
	Get(ctx context.Context, id int) (Book, error)
	List(ctx context.Context, list ListRules) ([]Book, error) // empty genre = all
	UpdateStock(ctx context.Context, id int, stock int) error
	Close() error // need this method if I want to return the interface in fabric

	Readyz(ctx context.Context) error
}

type BookRepositoryChange interface {
	PostBook(ctx context.Context, book Book) (*Book, error)
	PutBook(ctx context.Context, id int, book Book) (*Book, error)
	Delete(ctx context.Context, id int) (*Book, error)
	Close() error
}

type OrderRepositoryPlace interface {
	Place(ctx context.Context, customerID int, items []ItemInput) (orderID int, err error)
	Close() error // same logic
}

type OrderRepositoryPost interface {
	PostOrder(ctx context.Context, order Order) (*Order, error)
	Close() error
}

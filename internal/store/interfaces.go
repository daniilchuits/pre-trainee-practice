package store

import "context"

type BookRepository interface {
	Get(ctx context.Context, id int) (Book, error)
	List(ctx context.Context, genre string) ([]Book, error) // empty genre = all
	UpdateStock(ctx context.Context, id int, stock int) error
}

type OrderRepository interface {
	Place(ctx context.Context, customerID int, items []ItemInput) (orderID int, err error)
}

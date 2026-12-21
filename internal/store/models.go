package store

import "time"

type Book struct {
	ID         int
	AuthorID   int
	Title      string
	Year       int
	Genre      string
	PriceCents int
	Stock      int
}

type ItemInput struct {
	BookID int
	Qty    int
}

type Order struct {
	ID         int
	CustomerID int
	CreatedAt  time.Time
}

type ListRules struct {
	Genre  string
	Limit  int
	Offset int
}

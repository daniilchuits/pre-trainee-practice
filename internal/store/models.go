package store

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

package httpapi

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (inMem *inMemoryBooks) List(
	ctx context.Context,
	genre string,
) ([]store.Book, error) {

	var books []store.Book
	booksCh := make(chan []store.Book)

	for _, book := range inMem.book {
		if book.Genre == genre {
			books = append(books, book)
		}
	}
	booksCh <- books

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case b := <-booksCh:
		return b, nil
	}
}

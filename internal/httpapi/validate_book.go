package httpapi

import (
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func validateBook(book store.Book) error {
	if book.Genre == "" {
		return EmptyGenre
	} else if book.Year < 1000 {
		return fmt.Errorf("%w: %d", InvalidYear, book.Year)
	} else if book.Title == "" {
		return EmptyTitle
	} else if book.PriceCents <= 0 {
		return fmt.Errorf("%w: %d", InvalidPrice, book.PriceCents)
	} else if book.Stock <= 0 {
		return fmt.Errorf("%w: %d", InvalidStock, book.Stock)
	}
	return nil
}

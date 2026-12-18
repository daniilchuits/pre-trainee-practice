package httpapi

import (
	"errors"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func PaginateBooks(
	books []store.Book,
	limit int,
	offset int,
) ([]store.Book, error) {

	if offset > len(books) {
		return nil, errors.New("Books' len is less than offset")
	}
	books = books[offset:]

	if limit < 1 {
		return nil, errors.New("Limit is less than one")
	}
	limit = min(limit, len(books), 100)
	return books[:limit], nil
}

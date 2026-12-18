package usecases

import (
	"errors"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func paginateBooks(
	books []store.Book,
	limit int,
	offset int,
) ([]store.Book, error) {

	const defaultLimit = 20

	if offset > len(books) {
		return nil, errors.New("Books' len is less than offset")
	}
	books = books[offset:]

	if limit < 1 {
		return nil, errors.New("Limit is less than one")
	}
	limit = min(limit, len(books), 100)
	limit = max(limit, defaultLimit)
	return books[:limit], nil
}

package usecases

import (
	"errors"
	"fmt"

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

	if limit == 0 {
		limit = defaultLimit
	}
	limit = min(limit, defaultLimit, len(books))
	if limit < 1 {
		return nil, fmt.Errorf("Invalid limit. It is %d", limit)
	}
	return books[:limit], nil
}

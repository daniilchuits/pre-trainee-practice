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

	const (
		defaultLimit = 20
		maxLimit     = 100
	)

	if offset < 0 {
		return nil, errors.New("Invalid offset")
	} else if limit < 0 {
		return nil, errors.New("Invalid limit")
	}

	if limit == 0 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)

	if offset >= len(books) {
		return []store.Book{}, nil
	}

	end := min(limit+offset, len(books))

	return books[offset:end], nil

}

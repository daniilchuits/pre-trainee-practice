package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (manager *bookRepositoryManager) Get(
	ctx context.Context,
	id int,
) (store.Book, error) {

	query := `
		SELECT 
			id,
			author_id,
			title,
			year,
			genre,
			price_cents,
			stock
		FROM books
		WHERE id=$1
	`

	var book store.Book

	if err := manager.repo.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&book.ID,
		&book.AuthorID,
		&book.Title,
		&book.Year,
		&book.Genre,
		&book.PriceCents,
		&book.Stock,
	); err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return store.Book{}, store.ErrNotFound
		}
		return store.Book{}, err
	}
	return book, nil
}

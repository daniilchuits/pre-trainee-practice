package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *bookRepositoryManager) Delete(
	ctx context.Context,
	id int,
) (*store.Book, error) {

	query := `
		DELETE
		FROM books
		WHERE id=$1
		RETURNING 
			id,
			author_id,
			title,
			year,
			genre,
			price_cents,
			stock
	`

	var book store.Book
	if err := repo.repo.QueryRowContext(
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
			return nil, store.ErrNotFound
		}
		return nil, fmt.Errorf("Error %w: %w", store.ErrInvalid, err)
	}
	return &book, nil
}

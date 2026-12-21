package postgres

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *bookRepositoryManager) PostBook(
	ctx context.Context,
	book store.Book,
) (*store.Book, error) {

	query := `
		INSERT INTO books (
			author_id,
			title,
			year,
			genre,
			price_cents,
			stock,
		) VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id
	`

	var id int
	if err := repo.repo.QueryRowContext(
		ctx,
		query,
		book.AuthorID,
		book.Title,
		book.Year,
		book.Genre,
		book.PriceCents,
		book.Stock,
	).Scan(
		&id,
	); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, store.ErrInvalid
	}
	book.ID = id
	return &book, nil
}

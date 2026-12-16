package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

func (manager *bookRepositoryManager) List(
	ctx context.Context,
	genre string,
) ([]store.Book, error) {

	if genre != "" {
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
			WHERE genre=$1
		`

		rows, err := manager.repo.QueryContext(
			ctx, query, genre,
		)
		if err != nil {
			return nil, fmt.Errorf("Error selecting books by genre: %w", err)
		}
		defer rows.Close()

		var books []store.Book
		for rows.Next() {

			var book store.Book

			if err = rows.Scan(
				&book.ID,
				&book.AuthorID,
				&book.Title,
				&book.Year,
				&book.Genre,
				&book.PriceCents,
				&book.Stock,
			); err != nil {
				return nil, fmt.Errorf("Error scanning book: %w", err)
			}

			books = append(books, book)
		}

		if err = rows.Err(); err != nil {
			return nil, fmt.Errorf("Error scanning books: %w", err)
		}
		return books, nil

	} else {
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
		`

		rows, err := manager.repo.QueryContext(
			ctx, query,
		)
		if err != nil {
			return nil, fmt.Errorf("Error quering books: %w", err)
		}
		defer rows.Close()

		var books []store.Book
		for rows.Next() {

			var book store.Book

			if err = rows.Scan(
				&book.ID,
				&book.AuthorID,
				&book.Title,
				&book.Year,
				&book.Genre,
				&book.PriceCents,
				&book.Stock,
			); err != nil {
				return nil, fmt.Errorf("Error scanning book: %w", err)
			}

			books = append(books, book)
		}

		if err = rows.Err(); err != nil {
			return nil, fmt.Errorf("Error scanning books: %w", err)
		}
		return books, nil
	}
}

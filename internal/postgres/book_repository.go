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
			return store.Book{}, fmt.Errorf("Error %w", store.ErrNotFound)
		}
		return store.Book{}, err
	}
	return book, nil
}

func (manager *bookRepositoryManager) List(
	ctx context.Context,
	list store.ListRules,
) ([]store.Book, error) {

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

	queryWithGenre := `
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

	var (
		rows *sql.Rows
		err  error
	)

	if list.Genre == "" {
		rows, err = manager.repo.QueryContext(
			ctx, query,
		)
	} else {
		rows, err = manager.repo.QueryContext(
			ctx, queryWithGenre, list.Genre,
		)
	}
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

func (manager *bookRepositoryManager) UpdateStock(
	ctx context.Context,
	id int,
	stock int,
) error {

	if stock <= 0 {
		return fmt.Errorf("Error %w", store.ErrInvalid)
	}

	query := `
		SELECT stock FROM books WHERE id=$1
	`

	var currStock int
	if err := manager.repo.QueryRowContext(
		ctx, query, id,
	).Scan(
		&currStock,
	); err != nil {
		return fmt.Errorf("Error %w", store.ErrNotFound)
	}

	if stock > currStock {
		return fmt.Errorf("Error %w", store.ErrUnavailable)
	}

	query = `
		UPDATE books
		SET stock=stock-$1
		WHERE id=$2
	`

	_, err := manager.repo.ExecContext(
		ctx,
		query,
		stock,
		id,
	)
	if err != nil {
		return fmt.Errorf("Error %w", err)
	}
	return nil
}

func (manager *bookRepositoryManager) Readyz(ctx context.Context) error {
	return manager.repo.PingContext(ctx)
}

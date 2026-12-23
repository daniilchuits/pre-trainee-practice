package httpapi

import (
	"context"
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (inMem *inMemoryBooks) List(
	ctx context.Context,
	list store.ListRules,
) ([]store.Book, error) {

	if err := inMem.validateList(list); err != nil {
		return nil, err
	}

	var books []store.Book

	if list.Genre == "" {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return inMem.book, nil
	} else {
		for _, book := range inMem.book {
			if book.Genre == list.Genre {
				books = append(books, book)
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return books, nil
}

func (inMem *inMemoryBooks) Get(
	ctx context.Context,
	id int,
) (store.Book, error) {

	if id < 1 || id > len(inMem.book) {
		return store.Book{}, store.ErrInvalid
	}

	if ctx.Err() != nil {
		return store.Book{}, ctx.Err()
	}
	return inMem.book[id-1], nil
}

func (inMem *inMemoryBooks) UpdateStock(
	ctx context.Context,
	id int,
	stock int,
) error {

	if id < 1 || id > len(inMem.book) {
		return store.ErrInvalid
	}
	if stock < 0 {
		return store.ErrInvalid
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	currStock := (*inMem).book[id-1].Stock
	if currStock < stock {
		return store.ErrUnavailable
	}

	(*inMem).book[id-1].Stock = currStock - stock
	return nil
}

func (in *inMemoryBooks) PostBook(
	ctx context.Context,
	book store.Book,
) (*store.Book, error) {

	if err := validateBook(book); err != nil {
		return nil, fmt.Errorf("%w: %w", ValidateBook, err)
	}
	if err := validateAuthor(book); err != nil {
		return nil, fmt.Errorf("%w: %w", ValidateBook, err)
	}
	currMaxID++
	book.ID = currMaxID

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	in.book = append(in.book, book)
	return &book, nil
}

func (in *inMemoryBooks) PutBook(
	ctx context.Context,
	id int,
	book store.Book,
) (*store.Book, error) {

	idx, err := in.searchByID(id)
	if err != nil {
		return nil, err
	}
	if err = validateBook(book); err != nil {
		return nil, fmt.Errorf("%w: %w", ValidateBook, err)
	}
	if err = validateAuthor(book); err != nil {
		return nil, fmt.Errorf("%w: %w", ValidateBook, err)
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	book.ID = id
	(*in).book[idx] = book
	return &book, nil
}

func (in *inMemoryBooks) Delete(
	ctx context.Context,
	id int,
) (*store.Book, error) {

	idx, err := in.searchByID(id)
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	book := in.book[idx]
	in.book = append(in.book[:idx], in.book[idx+1:]...)
	return &book, nil
}

// Close() does nothing because in-memory
// storage has no resources to release
func (in *inMemoryBooks) Close() error {
	return nil
}

func (in *inMemoryBooks) Readyz(ctx context.Context) error {
	return nil
}

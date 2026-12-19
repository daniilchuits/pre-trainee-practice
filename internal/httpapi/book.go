package httpapi

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (inMem *inMemoryBooks) List(
	ctx context.Context,
	genre string,
) ([]store.Book, error) {

	var books []store.Book
	booksCh := make(chan []store.Book, 1)

	if genre != "" {
		for _, book := range inMem.book {
			if book.Genre == genre {
				books = append(books, book)
			}
		}
	} else {
		books = inMem.book
	}
	booksCh <- books

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case b := <-booksCh:
		return b, nil
	}
}

func (inMem *inMemoryBooks) Get(
	ctx context.Context,
	id int,
) (store.Book, error) {

	if id > len(inMem.book)+1 {
		return store.Book{}, store.ErrInvalid
	}

	if ctx.Err() != nil {
		return store.Book{}, ctx.Err()
	}
	return inMem.book[id], nil
}

func (inMem *inMemoryBooks) UpdateStock(
	ctx context.Context,
	id int,
	stock int,
) error {

	if id > len(inMem.book)+1 {
		return store.ErrInvalid
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	currStock := (*inMem).book[id].Stock
	if currStock < stock {
		return store.ErrUnavailable
	}

	(*inMem).book[id].Stock = currStock - stock
	return nil
}

// I don't know why but I implemented methods
// from store.BookRepository I DONT KNOW WHY

func (in *inMemoryBooks) PostBook(
	ctx context.Context,
	book store.Book,
) (*store.Book, error) {

	currMaxID++
	if err := validateBook(book); err != nil {
		return nil, err
	}
	if err := validateAuthor(book); err != nil {
		return nil, err
	}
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
		return nil, err
	}
	if err = validateAuthor(book); err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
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
	book := in.book[idx]
	in.book = append(in.book[:idx], in.book[idx:]...)
	return &book, nil
}

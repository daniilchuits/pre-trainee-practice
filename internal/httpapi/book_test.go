package httpapi

import (
	"context"
	"errors"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestList(t *testing.T) {

	inMem := NewInMemoryBooksGetUpdate()
	testCases := []struct {
		name string
		list store.ListRules

		expLen int
		expErr error
	}{
		{
			name: "ok req", expLen: 8,
		},
		{
			name: "ctx cancelled", expErr: context.Canceled,
		},
		{
			name: "no such a genre",
			list: store.ListRules{
				Genre: "turemnaya",
			},
			expLen: 0,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "ctx cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			list, err := inMem.List(ctx, tt.list)
			if err != nil {

				if !errors.Is(err, tt.expErr) {
					t.Fatalf(
						"Unexpected error, want %v, got %v",
						tt.expErr, err,
					)
				}
			}
			if len(list) != tt.expLen {
				t.Errorf(
					"Unexpected len, want %d, got %d",
					tt.expLen, len(list),
				)
			}
		})
	}
}

func TestGet(t *testing.T) {

	inMem := NewInMemoryBooksGetUpdate()
	testCases := []struct {
		name string
		id   int

		expErr error
	}{
		{
			name: "ok", id: 1,
		},
		{
			name:   "ctx cancelled",
			id:     1,
			expErr: context.Canceled,
		},
		{
			name:   "zero id",
			id:     0,
			expErr: store.ErrInvalid,
		},
		{
			name:   "big id",
			id:     11,
			expErr: store.ErrInvalid,
		},
		{
			name:   "negative id",
			id:     -1,
			expErr: store.ErrInvalid,
		},
	}

	for _, tt := range testCases {
		ctx := context.Background()
		if tt.name == "ctx cancelled" {
			var cancel context.CancelFunc
			ctx, cancel = context.WithCancel(ctx)
			cancel()
		}
		t.Run(tt.name, func(t *testing.T) {
			book, err := inMem.Get(ctx, tt.id)
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %d, got %d",
					tt.expErr, err,
				)
			}
			var emptyBook store.Book
			if err == nil && book == emptyBook {
				t.Fatal(
					"Unexpected book struct, want non-empty, but it's empty",
				)
			}
		})
	}
}

func TestUpdateStock(t *testing.T) {

	inMem := NewInMemoryBooksGetUpdate()
	testCases := []struct {
		name  string
		id    int
		stock int

		expErr error
	}{
		{
			name:  "ok",
			id:    1,
			stock: 1,
		},
		{
			name:   "ctx cancelled",
			id:     1,
			stock:  1,
			expErr: context.Canceled,
		},
		{
			name:   "invalid id",
			id:     0,
			stock:  1,
			expErr: store.ErrInvalid,
		},
		{
			name:   "invalid stock",
			id:     1,
			stock:  -1,
			expErr: store.ErrInvalid,
		},
		{
			name:   "big stock",
			id:     1,
			stock:  11,
			expErr: store.ErrUnavailable,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "ctx cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			err := inMem.UpdateStock(ctx, tt.id, tt.stock)
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
		})
	}
}

func TestPostBook(t *testing.T) {
	inMem := NewInMemoryBooksChange()
	validBook := store.Book{
		AuthorID:   1,
		Title:      "1984",
		Year:       1949,
		Genre:      "fiction",
		PriceCents: 1250,
		Stock:      10,
	}
	invalidBook := validBook
	invalidBook.AuthorID = 10

	testCases := []struct {
		name string
		book store.Book

		expErr error
	}{
		{
			name: "ok",
			book: validBook,
		},
		{
			name:   "ctx cancelled",
			book:   validBook,
			expErr: context.Canceled,
		},
		{
			name:   "invalid book",
			book:   invalidBook,
			expErr: ValidateBook,
		},
		{
			name:   "invalid book + ctx cancelled",
			book:   invalidBook,
			expErr: ValidateBook,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			switch tt.name {
			case "ctx cancelled", "invalid book + ctx cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			var emptyBook store.Book
			got, err := inMem.PostBook(ctx, tt.book)
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
			if err == nil && *got == emptyBook {
				t.Error(
					"Unexpected book, got zero-value struct",
				)
			}
		})
	}
}

func TestPutBook(t *testing.T) {

	inMem := NewInMemoryBooksChange()
	validBook := store.Book{
		AuthorID:   1,
		Title:      "1984",
		Year:       1949,
		Genre:      "fiction",
		PriceCents: 1250,
		Stock:      10,
	}
	invalidBook := validBook
	invalidBook.AuthorID = 10
	testCases := []struct {
		name string
		id   int
		book store.Book

		expErr error
	}{
		{
			name: "ok",
			id:   1,
			book: validBook,
		},
		{
			name:   "ctx cancelled",
			id:     1,
			book:   validBook,
			expErr: context.Canceled,
		},
		{
			name:   "wrong id",
			id:     10,
			book:   validBook,
			expErr: BookNotFound,
		},
		{
			name:   "invalid book",
			id:     1,
			book:   invalidBook,
			expErr: AuthorNotFound,
		},
		{
			name:   "ctx cancelled + wrong id + invalid book",
			id:     10,
			book:   invalidBook,
			expErr: BookNotFound,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "ctx cancelled" ||
				tt.name == "ctx cancelled + wrong id + invalid book" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			got, err := inMem.PutBook(ctx, tt.id, tt.book)
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
			var emptyBook store.Book
			if err == nil && *got == emptyBook {
				t.Error(
					"Unexpected book, got zero-value struct",
				)
			}
		})
	}
}

func TestDelete(t *testing.T) {

	inMem := NewInMemoryBooksChange()
	testCases := []struct {
		name string
		id   int

		expErr error
	}{
		{
			name: "ok",
			id:   1,
		},
		{
			name:   "re-deletion",
			id:     1,
			expErr: BookNotFound,
		},
		{
			name:   "ctx cancelled",
			id:     2,
			expErr: context.Canceled,
		},
		{
			name:   "ctx cancelled + re-deletion",
			id:     1,
			expErr: BookNotFound,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "ctx cancelled" ||
				tt.name == "ctx cancelled + re-deletion" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			got, err := inMem.Delete(ctx, tt.id)
			if !errors.Is(err, tt.expErr) {
				t.Fatalf(
					"Unexpected error, want %v, got %v",
					tt.expErr, err,
				)
			}
			var emptyBook store.Book
			if err == nil && *got == emptyBook {
				t.Error(
					"Unexpected book, got zero-value struct",
				)
			}
		})
	}
}

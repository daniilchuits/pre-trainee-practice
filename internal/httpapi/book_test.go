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

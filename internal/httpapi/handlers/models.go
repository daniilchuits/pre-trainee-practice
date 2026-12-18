package handlers

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type listReq struct {
	Genre  string `json:"genre"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

func (l listReq) toParams() usecases.ListParams {
	return usecases.ListParams{
		Genre:  l.Genre,
		Limit:  l.Limit,
		Offset: l.Offset,
	}
}

type book struct {
	ID         int    `json:"id"`
	AuthorID   int    `json:"author_id"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	Genre      string `json:"genre"`
	PriceCents int    `json:"price_cents"`
	Stock      int    `json:"stock"`
}

func (b book) toStore() store.Book {
	return store.Book{
		AuthorID:   b.AuthorID,
		Title:      b.Title,
		Year:       b.Year,
		Genre:      b.Genre,
		PriceCents: b.PriceCents,
		Stock:      b.Stock,
	}
}

func backToHTTPBook(b *store.Book) book {
	return book{
		ID:         b.ID,
		AuthorID:   b.AuthorID,
		Title:      b.Title,
		Year:       b.Year,
		Genre:      b.Genre,
		PriceCents: b.PriceCents,
		Stock:      b.Stock,
	}
}

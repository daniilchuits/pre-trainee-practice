package handlers

import (
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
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

type Order struct {
	ID         int       `json:"id"`
	CustomerID int       `json:"customer_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (o Order) toDomain() httpapi.Order {
	return httpapi.Order{
		CustomerID: o.CustomerID,
		CreatedAt:  o.CreatedAt,
	}
}

func backToHTTPOrder(order *httpapi.Order) Order {
	return Order{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		CreatedAt:  order.CreatedAt,
	}
}

type errorResponse struct {
	Err respError `json:"error"`
}

type respError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

var (
	notFound         = "not_found"
	invalid          = "invalid"
	unavailable      = "unavailable"
	internal         = "internal_server_error"
	badInt           = "bad_integer"
	methodNotAllowed = "method_not_allowed"
	encoding         = "error_encoding"
	decoding         = "error_decoding"
	badRequest       = "bad_request"
	convertingID     = "error_converting"
)

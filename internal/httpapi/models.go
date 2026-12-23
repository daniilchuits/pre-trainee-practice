package httpapi

import (
	"errors"
	"time"
)

type Customer struct {
	ID    int
	Name  string
	Email string
}

type Author struct {
	ID   int
	Name string
}

type Order struct {
	ID         int
	CustomerID int
	CreatedAt  time.Time
}

type ListReq struct {
	Genre  string
	Limit  int
	Offset int
}

var (
	AuthorNotFound error = errors.New("Author is not found")
	EmptyGenre     error = errors.New("Empty book's genre")
	InvalidYear    error = errors.New("Invalid year of book")
	EmptyTitle     error = errors.New("Empty book's title")
	InvalidPrice   error = errors.New("Invalid price")
	InvalidStock   error = errors.New("Invalid stock")
	ValidateBook   error = errors.New("Error validating book")
	ValidateList   error = errors.New("Error validating list")

	CustomerNotExists error = errors.New("Customer with that ID do not exists")

	BookNotFound error = errors.New("Book is not found")

	NullCustomerID error = errors.New("Null customer_id")
	NullCreatedAt  error = errors.New("Null created_at")

	AllowOriginMsg   = "Access-Control-Allow-Origin"
	AllowHeadersMsg  = "Access-Control-Allow-Headers"
	Allowed          = "Content-Type, X-API-Key"
	AllowMethodsMsg  = "Access-Control-Allow-Methods"
	AllowMethodsList = "GET, POST, PUT, DELETE, OPTIONS"
	Unauthorized     = "unauthorized"
	RateLimit        = "rate_limited"
	MaxRequests      = 100
	Hostname         = "hostname"
)

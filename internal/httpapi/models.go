package httpapi

import "errors"

type Customer struct {
	ID    int
	Name  string
	Email string
}

type respError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Author struct {
	ID   int
	Name string
}

var (
	AuthorNotFound error = errors.New("Author is not found")
)

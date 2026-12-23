package httpapi

import "github.com/daniilchuits/pre-trainee-practice/internal/store"

var customers = []Customer{
	{1, "Alice", "alice@example.com"},
	{2, "Bob", "bob@example.com"},
	{3, "Carol", "carol@example.com"},
	{4, "Dave", "dave@example.com"},
	{5, "Eve", "eve@example.com"},
}

var books = []store.Book{
	{
		ID:         1,
		AuthorID:   1,
		Title:      "1984",
		Year:       1949,
		Genre:      "fiction",
		PriceCents: 1250,
		Stock:      10,
	},
	{
		ID:         2,
		AuthorID:   1,
		Title:      "Animal Farm",
		Year:       1945,
		Genre:      "fiction",
		PriceCents: 900,
		Stock:      5,
	},
	{
		ID:         3,
		AuthorID:   2,
		Title:      "Pride and Prejudice",
		Year:       1813,
		Genre:      "fiction",
		PriceCents: 1100,
		Stock:      8,
	},
	{
		ID:         4,
		AuthorID:   2,
		Title:      "Emma",
		Year:       1815,
		Genre:      "fiction",
		PriceCents: 1000,
		Stock:      4,
	},
	{
		ID:         5,
		AuthorID:   3,
		Title:      "The Hobbit",
		Year:       1937,
		Genre:      "fantasy",
		PriceCents: 1500,
		Stock:      20,
	},
	{
		ID:         6,
		AuthorID:   3,
		Title:      "The Lord of the Rings",
		Year:       1954,
		Genre:      "fantasy",
		PriceCents: 2500,
		Stock:      7,
	},
	{
		ID:         7,
		AuthorID:   4,
		Title:      "Murder on the Orient Express",
		Year:       1934,
		Genre:      "mystery",
		PriceCents: 850,
		Stock:      12,
	},
	{
		ID:         8,
		AuthorID:   4,
		Title:      "And Then There Were None",
		Year:       1939,
		Genre:      "mystery",
		PriceCents: 800,
		Stock:      6,
	},
}

var currMaxID int = 8

var authors = []Author{
	{ID: 1, Name: "George Orwell"},
	{ID: 2, Name: "Jane Austen"},
	{ID: 3, Name: "J.R.R. Tolkien"},
	{ID: 4, Name: "Agatha Christie"},
}

var orders []store.Order

var currMaxOrderID int = 0

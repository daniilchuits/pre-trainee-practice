package httpapi

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type inMemoryBooks struct {
	book      []store.Book
	customers []Customer
}

type inMemoryOrders struct {
	customers []Customer
	orders    []store.Order
}

func NewInMemoryBooksGetUpdate() store.BookRepositoryGetUpdate {
	return &inMemoryBooks{
		book:      books,
		customers: customers,
	}
}

func NewInMemoryBooksChange() store.BookRepositoryChange {
	return &inMemoryBooks{
		book:      books,
		customers: customers,
	}
}

func NewInMemoryOrdersPostOrder() store.OrderRepositoryPost {
	return &inMemoryOrders{
		customers: customers,
		orders:    orders,
	}
}

func NewInMemoryOrdersPlace() store.OrderRepositoryPlace {
	return &inMemoryOrders{
		customers: customers,
		orders:    orders,
	}
}

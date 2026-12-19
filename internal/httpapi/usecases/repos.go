package usecases

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

type BookRepositoryUsecase struct {
	repo httpapi.InMemoryBookRepository
}

func NewBookRepository() *BookRepositoryUsecase {
	return &BookRepositoryUsecase{
		repo: httpapi.NewInMemoryBooks(),
	}
}

type OrderRepositoryUsecase struct {
	repo httpapi.InMemoryOrderRepository
}

func NewOrderRepository() *OrderRepositoryUsecase {
	return &OrderRepositoryUsecase{
		repo: httpapi.NewInMemoryOrders(),
	}
}

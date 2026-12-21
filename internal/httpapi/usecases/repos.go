package usecases

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

type BookRepositoryUsecase struct {
	repo httpapi.InMemoryBookRepository
}

func NewBookRepositoryInMemory() *BookRepositoryUsecase {
	return &BookRepositoryUsecase{
		repo: httpapi.NewInMemoryBooks(),
	}
}

type OrderRepositoryUsecase struct {
	repo httpapi.InMemoryOrderRepository
}

func NewOrderRepositoryInMemory() *OrderRepositoryUsecase {
	return &OrderRepositoryUsecase{
		repo: httpapi.NewInMemoryOrders(),
	}
}

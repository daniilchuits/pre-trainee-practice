package usecases

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/postgres"
)

type BookRepositoryUsecase struct {
	repo httpapi.InMemoryBookRepository
}

func NewBookRepositoryInMemory() *BookRepositoryUsecase {
	return &BookRepositoryUsecase{
		repo: httpapi.NewInMemoryBooks(),
	}
}

func NewBookRepositoryPostgres() (*BookRepositoryUsecase, error) {
	repo, err := postgres.NewBookRepositoryManager()
	if err != nil {
		return nil, err
	}
	return &BookRepositoryUsecase{
		repo: repo,
	}, nil
}

//

type OrderRepositoryUsecase struct {
	repo httpapi.InMemoryOrderRepository
}

func NewOrderRepositoryInMemory() *OrderRepositoryUsecase {
	return &OrderRepositoryUsecase{
		repo: httpapi.NewInMemoryOrders(),
	}
}

func NewOrderRepositoryPostgres() (*OrderRepositoryUsecase, error) {
	repo, err := postgres.NewOrderRepositoryManager()
	if err != nil {
		return nil, err
	}
	return &OrderRepositoryUsecase{
		repo: repo,
		// need to implement postgres.orderRepository.PostOrder
		// and add it to store.OrderRepository
	}, nil
}

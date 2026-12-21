package handlers

import "github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"

type orderRepository struct {
	repo *usecases.OrderRepositoryUsecase
}

func NewOrderRepositoryInMemory() *orderRepository {
	return &orderRepository{
		repo: usecases.NewOrderRepositoryInMemory(),
	}
}

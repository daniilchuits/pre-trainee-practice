package handlers

import "github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"

type orderRepository struct {
	repo *usecases.OrderRepositoryUsecase
}

func NewOrderRepository() *orderRepository {
	return &orderRepository{
		repo: usecases.NewOrderRepository(),
	}
}

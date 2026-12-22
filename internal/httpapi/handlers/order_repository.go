package handlers

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"
)

type orderRepository struct {
	repo *usecases.OrderRepositoryUsecase
}

func NewOrderRepositoryInMemory() *orderRepository {
	return &orderRepository{
		repo: usecases.NewOrderRepositoryInMemory(),
	}
}

func NewOrderRepositoryPostgres() (*orderRepository, error) {
	repo, err := usecases.NewOrderRepositoryPostgres()
	if err != nil {
		return nil, err
	}
	return &orderRepository{
		repo: repo,
	}, nil
}

func (o *orderRepository) Close() error {
	return o.repo.Close()
}

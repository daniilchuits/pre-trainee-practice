package usecases

import (
	"context"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/postgres"
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

type BookRepositoryUsecase struct {
	repoGet    store.BookRepositoryGetUpdate
	repoChange store.BookRepositoryChange
}

func (b *BookRepositoryUsecase) Close() error {
	if err := b.repoChange.Close(); err != nil {
		return err
	}
	if err := b.repoGet.Close(); err != nil {
		return err
	}
	return nil
}

func NewBookRepositoryInMemory() *BookRepositoryUsecase {
	return &BookRepositoryUsecase{
		repoGet:    httpapi.NewInMemoryBooksGetUpdate(),
		repoChange: httpapi.NewInMemoryBooksChange(),
	}
}

func NewBookRepositoryPostgres() (*BookRepositoryUsecase, error) {
	repoGet, err := postgres.NewBookRepositoryManagerGetUpdate()
	if err != nil {
		return nil, err
	}
	repoChange, err := postgres.NewBookRepositoryManagerChange()
	if err != nil {
		return nil, err
	}
	return &BookRepositoryUsecase{
		repoGet:    repoGet,
		repoChange: repoChange,
	}, nil
}

func (b *BookRepositoryUsecase) Readyz(ctx context.Context) error {
	return b.repoGet.Readyz(ctx)
}

//

type OrderRepositoryUsecase struct {
	repoPlace store.OrderRepositoryPlace
	repoPost  store.OrderRepositoryPost
}

func NewOrderRepositoryInMemory() *OrderRepositoryUsecase {
	return &OrderRepositoryUsecase{
		repoPlace: httpapi.NewInMemoryOrdersPlace(),
		repoPost:  httpapi.NewInMemoryOrdersPostOrder(),
	}
}

func NewOrderRepositoryPostgres() (*OrderRepositoryUsecase, error) {
	repoPlace, err := postgres.NewOrderRepositoryManagerPlace()
	if err != nil {
		return nil, err
	}
	repoPost, err := postgres.NewOrderRepositoryManagerPost()
	if err != nil {
		return nil, err
	}
	return &OrderRepositoryUsecase{
		repoPlace: repoPlace,
		repoPost:  repoPost,
	}, nil
}

func (o *OrderRepositoryUsecase) Close() error {
	if err := o.repoPlace.Close(); err != nil {
		return err
	}
	if err := o.repoPost.Close(); err != nil {
		return err
	}
	return nil
}

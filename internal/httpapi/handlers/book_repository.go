package handlers

import (
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"
)

type bookRepository struct {
	repo usecases.BookRepositoryUsecase
}

func NewBookRepository() *bookRepository {
	return &bookRepository{
		repo: *usecases.NewBookRepository(),
	}
}

//

type ListReq struct {
	Genre  string `json:"genre"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

func (l ListReq) toParams() usecases.ListParams {
	return usecases.ListParams{
		Genre:  l.Genre,
		Limit:  l.Limit,
		Offset: l.Offset,
	}
}

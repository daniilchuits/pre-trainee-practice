package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/usecases"
)

type bookRepository struct {
	repo usecases.BookRepositoryUsecase
}

func NewBookRepositoryInMemory() *bookRepository {
	return &bookRepository{
		repo: *usecases.NewBookRepositoryInMemory(),
	}
}

func NewBookRepositoryPostgres() (*bookRepository, error) {

	repo, err := usecases.NewBookRepositoryPostgres()
	if err != nil {
		return nil, err
	}
	return &bookRepository{
		repo: *repo,
	}, nil
}

func (b *bookRepository) Close() error {
	return b.repo.Close()
}

func (b *bookRepository) Readyz(w http.ResponseWriter, r *http.Request) {
	if err := b.repo.Readyz(r.Context()); err != nil {
		writeError(
			w,
			503,
			notReady,
			"storage is not ready",
		)
	}

	msg := struct {
		Message string `json:"message"`
	}{
		Message: ready,
	}
	if err := json.NewEncoder(w).Encode(msg); err != nil {
		writeError(
			w,
			500,
			decoding,
			"error decoding status",
		)
	}
}

package postgres

import (
	"database/sql"
	"os"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type bookRepositoryManager struct {
	repo *sql.DB
}

//

func NewBookRepositoryManager(
	url string,
) (store.BookRepository, error) {

	repo, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	if err = pingWithRetries(repo); err != nil {
		return nil, err
	}
	return &bookRepositoryManager{repo: repo}, nil
}

func (manager *bookRepositoryManager) Close() error {
	return manager.repo.Close()
}

//

func pingWithRetries(repo *sql.DB) error {

	var err error

	for range 6 {
		if err = repo.Ping(); err == nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return err
}

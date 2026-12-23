package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type bookRepositoryManager struct {
	repo *sql.DB
}

type orderRepositoryManager struct {
	repo *sql.DB
	tx   *sql.Tx
}

//

func NewBookRepositoryManagerGetUpdate() (store.BookRepositoryGetUpdate, error) {

	repo, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	if err = pingWithRetries(repo); err != nil {
		return nil, err
	}
	settingsForDB(repo)
	return &bookRepositoryManager{repo: repo}, nil
}

func NewBookRepositoryManagerChange() (store.BookRepositoryChange, error) {

	repo, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	if err = pingWithRetries(repo); err != nil {
		return nil, err
	}
	settingsForDB(repo)
	return &bookRepositoryManager{repo: repo}, nil
}

func (manager *bookRepositoryManager) Close() error {
	return manager.repo.Close()
}

//

func NewOrderRepositoryManagerPlace() (store.OrderRepositoryPlace, error) {

	repo, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	if err = pingWithRetries(repo); err != nil {
		return nil, err
	}
	settingsForDB(repo)
	return &orderRepositoryManager{repo: repo}, nil
}

func NewOrderRepositoryManagerPost() (store.OrderRepositoryPost, error) {

	repo, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	if err = pingWithRetries(repo); err != nil {
		return nil, err
	}
	settingsForDB(repo)
	return &orderRepositoryManager{repo: repo}, nil
}

func (manager *orderRepositoryManager) newTx(
	ctx context.Context,
) error {
	tx, err := manager.repo.BeginTx(ctx, nil)
	if err != nil {
		return nil
	}
	manager.tx = tx
	return nil
}

func (manager *orderRepositoryManager) Close() error {
	return manager.repo.Close()
}

//

func pingWithRetries(repo *sql.DB) error {

	var err error

	for range 6 {
		if err = repo.Ping(); err == nil {
			return nil
		}
		time.Sleep(3 * time.Second)
	}
	return fmt.Errorf("Error pinging: %w", err)
}

//

func settingsForDB(repo *sql.DB) {
	repo.SetMaxOpenConns(10)
	repo.SetMaxIdleConns(5)
	repo.SetConnMaxLifetime(30 * time.Minute)
}

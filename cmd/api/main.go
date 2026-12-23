package main

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/middleware"
)

func fatalErr(err error, msg string) {
	if err != nil {
		panic(fmt.Sprintf("Error %s: %v", msg, err))
	}
}

func main() {

	mux := http.NewServeMux()
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)
	panicHandler := middleware.Chain(
		http.HandlerFunc(handlers.HandlerPanic),
		middleware.Recovery(logger),
		middleware.Logging(logger),
	)

	var books interface {
		ListBooks(w http.ResponseWriter, r *http.Request)
		OneBook(w http.ResponseWriter, r *http.Request)
		PostBook(w http.ResponseWriter, r *http.Request)
		PutBook(w http.ResponseWriter, r *http.Request)
		DeleteBook(w http.ResponseWriter, r *http.Request)
		Readyz(w http.ResponseWriter, r *http.Request)

		Close() error
	}
	var orders interface {
		PostOrder(w http.ResponseWriter, r *http.Request)

		Close() error
	}

	if os.Getenv("DATABASE_URL") == "" {
		books = handlers.NewBookRepositoryInMemory()
		orders = handlers.NewOrderRepositoryInMemory()
	} else {
		var err error
		books, err = handlers.NewBookRepositoryPostgres()
		fatalErr(err, "connecting books' repo")
		orders, err = handlers.NewOrderRepositoryPostgres()
		fatalErr(err, "creating orders' repo")
	}
	defer func() {
		_ = books.Close()
		_ = orders.Close()
	}()
	rl := middleware.NewRateLimiter()
	listHandler := middleware.Chain(
		http.HandlerFunc(books.ListBooks),
		middleware.Recovery(logger),
		middleware.Logging(logger),
		middleware.CORS,
		middleware.Auth,
		rl.RateLimit,
	)
	// will add a func in main package to wrap all the handlers

	mux.Handle("GET /api/books", listHandler)
	mux.HandleFunc("GET /api/books/{id}", books.OneBook)
	mux.HandleFunc("POST /api/books", books.PostBook)
	mux.HandleFunc("PUT /api/books/{id}", books.PutBook)
	mux.HandleFunc("DELETE /api/books/{id}", books.DeleteBook)
	mux.HandleFunc("POST /api/orders", orders.PostOrder)
	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /readyz", books.Readyz)
	mux.Handle("GET /panic", panicHandler)

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

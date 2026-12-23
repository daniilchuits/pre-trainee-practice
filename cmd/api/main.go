package main

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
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
	rl := middleware.NewRateLimiter(httpapi.MaxRequests)
	listHandler := wrap(logger, rl, http.HandlerFunc(books.ListBooks))
	oneHandler := wrap(logger, rl, http.HandlerFunc(books.OneBook))
	postBookHandler := wrap(logger, rl, http.HandlerFunc(books.PostBook))
	putHandler := wrap(logger, rl, http.HandlerFunc(books.PutBook))
	deleteHandler := wrap(logger, rl, http.HandlerFunc(books.DeleteBook))
	postOrderHandler := wrap(logger, rl, http.HandlerFunc(orders.PostOrder))
	// will add a func in main package to wrap all the handlers

	mux.Handle("GET /api/books", listHandler)
	mux.Handle("GET /api/books/{id}", oneHandler)
	mux.Handle("POST /api/books", postBookHandler)
	mux.Handle("PUT /api/books/{id}", putHandler)
	mux.Handle("DELETE /api/books/{id}", deleteHandler)
	mux.Handle("POST /api/orders", postOrderHandler)
	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /readyz", books.Readyz)
	mux.Handle("GET /panic", panicHandler)

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

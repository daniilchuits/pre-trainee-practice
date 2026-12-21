package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
)

func main() {

	mux := http.NewServeMux()

	var books interface {
		ListBooks(w http.ResponseWriter, r *http.Request)
		OneBook(w http.ResponseWriter, r *http.Request)
		PostBook(w http.ResponseWriter, r *http.Request)
		PutBook(w http.ResponseWriter, r *http.Request)
		DeleteBook(w http.ResponseWriter, r *http.Request)
	}
	var orders interface {
		PostOrder(w http.ResponseWriter, r *http.Request)
	}

	if os.Getenv("DATABASE_URL") == "" {
		books = handlers.NewBookRepositoryInMemory()
		orders = handlers.NewOrderRepositoryInMemory()
	} else {
		log.Println("Database url set:", os.Getenv("DATABASE_URL"))
		return
	}

	mux.HandleFunc("GET /api/books", books.ListBooks)
	mux.HandleFunc("GET /api/books/{id}", books.OneBook)
	mux.HandleFunc("POST /api/books", books.PostBook)
	mux.HandleFunc("PUT /api/books/{id}", books.PutBook)
	mux.HandleFunc("DELETE /api/books/{id}", books.DeleteBook)
	mux.HandleFunc("POST /api/orders", orders.PostOrder)

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
)

func main() {

	mux := http.NewServeMux()

	inMemoryBooks := handlers.NewBookRepository()
	inMemoryOrders := handlers.NewOrderRepository()

	mux.HandleFunc("GET /api/books", inMemoryBooks.ListBooks)
	mux.HandleFunc("GET /api/books/{id}", inMemoryBooks.OneBook)
	mux.HandleFunc("POST /api/books", inMemoryBooks.PostBook)
	mux.HandleFunc("PUT /api/books/{id}", inMemoryBooks.PutBook)
	mux.HandleFunc("DELETE /api/books/{id}", inMemoryBooks.DeleteBook)
	mux.HandleFunc("POST /api/orders", inMemoryOrders.PostOrder)

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

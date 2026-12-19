package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi/handlers"
)

func main() {

	mux := http.NewServeMux()

	inMemory := handlers.NewBookRepository()

	mux.HandleFunc("GET /api/books", inMemory.ListBooks)
	mux.HandleFunc("GET /api/books/{id}", inMemory.OneBook)
	mux.HandleFunc("POST /api/books", inMemory.PostBook)
	mux.HandleFunc("PUT /api/books/{id}", inMemory.PutBook)
	mux.HandleFunc("DELETE /api/books/{id}", inMemory.DeleteBook)

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

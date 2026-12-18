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

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func main() {

	mux := http.NewServeMux()

	inMemory := httpapi.NewInMemoryBooks()

	mux.HandleFunc("/api/books")

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

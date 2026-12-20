package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func (repo *bookRepository) PutBook(w http.ResponseWriter, r *http.Request) {

	const maxBodySize = 1 << 20

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	defer r.Body.Close()

	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		http.Error(w, "Method not allowed", 405)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Can't get id from url", 400)
		return
	}

	var book book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, "Error decoding request", 400)
		return
	}

	retBook, err := repo.repo.PutBook(r.Context(), id, book.toStore())
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		} else if errors.Is(err, httpapi.AuthorNotFound) {
			http.Error(w, "Autho not found", 404)
			return
		} else if errors.Is(err, httpapi.BookNotFound) {
			http.Error(w, "Book not found", 404)
			return
		}

		log.Println("Error putting book:", err)
		http.Error(w, "Internal server error", 500)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPBook(retBook)); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

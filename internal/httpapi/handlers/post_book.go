package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func (repo *bookRepository) PostBook(w http.ResponseWriter, r *http.Request) {

	const maxBodySize = 1 << 20

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	defer r.Body.Close()

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", 405)
		return
	}

	w.WriteHeader(201)

	var book book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, "Error decoding request", 400)
		return
	}

	retBook, err := repo.repo.PostBook(r.Context(), book.toStore())
	if err != nil {

		if errors.Is(err, httpapi.AuthorNotFound) {
			http.Error(w, "Unknown author", 400)
			return
		} else if errors.Is(err, context.Canceled) {
			return
		}
		log.Println("Error posting book:", err)
		http.Error(w, "Internal server error", 500)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPBook(retBook)); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

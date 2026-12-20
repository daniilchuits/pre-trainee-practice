package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *bookRepository) OneBook(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", 405)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Can't get id from url", 400)
		return
	}

	book, err := repo.repo.OneBook(r.Context(), id)
	if err != nil {

		if errors.Is(err, context.Canceled) {
			return
		} else if errors.Is(err, store.ErrInvalid) {
			http.Error(w, "Wrong book's id", 400)
			return
		}
		log.Println("Error getting one book:", err)
		http.Error(w, "Internal server error", 500)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPBook(book)); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

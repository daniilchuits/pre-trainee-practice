package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func (repo *bookRepository) DeleteBook(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		http.Error(w, "Method not allowed", 405)
		return
	}

	w.WriteHeader(204)

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Can't get id from url", 400)
		return
	}

	book, err := repo.repo.DeleteBook(r.Context(), id)
	if err != nil {

		if errors.Is(err, httpapi.BookNotFound) {
			http.Error(w, "Book not found", 404)
			return
		}
		log.Println("Error deleting:", err)
		http.Error(w, "Internal server error", 500)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPBook(book)); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

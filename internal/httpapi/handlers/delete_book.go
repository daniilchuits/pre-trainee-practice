package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *bookRepository) DeleteBook(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		WriteError(
			w,
			http.StatusMethodNotAllowed,
			methodNotAllowed,
			"method is not allowed",
		)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteError(w, 400, badInt, fmt.Sprintf("can't convert %s to int", idStr))
		return
	}

	book, err := repo.repo.DeleteBook(r.Context(), id)
	if err != nil {

		if errors.Is(err, httpapi.BookNotFound) {
			WriteError(w, 404, notFound, fmt.Sprintf("book with id %d not found", id))
			return
		} else if errors.Is(err, store.ErrInvalid) {
			WriteError(w, 409, invalid, "invalid to delete")
			log.Println("Invalid error:", err)
			return
		}
		log.Println("Error deleting:", err)
		WriteError(w, 500, internal, "Internal server error while deleting")
		return
	}

	w.WriteHeader(204)
	if err = json.NewEncoder(w).Encode(backToHTTPBook(book)); err != nil {
		WriteError(w, 500, encoding, "error encoding")
		return
	}
}

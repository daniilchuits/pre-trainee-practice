package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (repo *bookRepository) OneBook(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(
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
		writeError(
			w,
			http.StatusBadRequest,
			convertingID,
			fmt.Sprintf("error converting id: %v", err),
		)
		return
	}

	book, err := repo.repo.OneBook(r.Context(), id)
	if err != nil {

		if errors.Is(err, context.Canceled) {
			return
		} else if errors.Is(err, store.ErrInvalid) {
			log.Printf("Book with id %d was not found", id)
			writeError(
				w,
				http.StatusBadRequest,
				notFound,
				"book was not found",
			)
			return
		}
		log.Println("Error getting one book:", err)
		writeError(
			w,
			500,
			internal,
			"internal server error while getting book",
		)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPBook(book)); err != nil {
		log.Println("Error encoding book:", err)
		writeError(
			w,
			500,
			encoding,
			"error encoding book",
		)
		return
	}
}

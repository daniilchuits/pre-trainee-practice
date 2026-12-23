package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
		WriteError(
			w,
			http.StatusBadRequest,
			convertingID,
			fmt.Sprintf("error converting id: %v", err),
		)
		return
	}

	var book book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		log.Println("Error decoding request:", err)
		WriteError(
			w,
			400,
			decoding,
			"error decoding request",
		)
		return
	}

	retBook, err := repo.repo.PutBook(r.Context(), id, book.toStore())
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		} else if errors.Is(err, httpapi.AuthorNotFound) {
			WriteError(
				w,
				404,
				notFound,
				"author not found",
			)
			return
		} else if errors.Is(err, httpapi.BookNotFound) {
			log.Printf("Book with id %d was not found", id)
			WriteError(
				w,
				http.StatusBadRequest,
				notFound,
				"book was not found",
			)
			return
		} else if errors.Is(err, httpapi.ValidateBook) {
			log.Println("Validation error:", err)
			WriteError(
				w,
				400,
				invalid,
				"validation error",
			)
		}

		log.Println("Error putting book:", err)
		WriteError(
			w,
			500,
			internal,
			"internal server error while putting book",
		)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPBook(retBook)); err != nil {
		log.Println("Error encoding book:", err)
		WriteError(
			w,
			500,
			encoding,
			"error encoding book",
		)
		return
	}
}

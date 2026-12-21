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
		writeError(
			w,
			http.StatusMethodNotAllowed,
			methodNotAllowed,
			"method is not allowed",
		)
		return
	}

	var book book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		log.Println("Error decoding request:", err)
		writeError(
			w,
			400,
			decoding,
			"error decoding request",
		)
		return
	}

	retBook, err := repo.repo.PostBook(r.Context(), book.toStore())
	if err != nil {

		if errors.Is(err, httpapi.AuthorNotFound) {
			writeError(
				w,
				404,
				notFound,
				"author not found",
			)
			return
		} else if errors.Is(err, context.Canceled) {
			return
		} else if errors.Is(err, httpapi.ValidateBook) {
			writeError(
				w,
				400,
				invalid,
				"empty title",
			)
			return
		}
		log.Println("Error posting book:", err)
		writeError(
			w,
			500,
			internal,
			"internal server error while posting book",
		)
		return
	}

	w.WriteHeader(201)
	if err = json.NewEncoder(w).Encode(backToHTTPBook(retBook)); err != nil {
		log.Println("Error while encoding:", err)
		writeError(
			w,
			500,
			encoding,
			"internal server error while encoding",
		)
		return
	}
}

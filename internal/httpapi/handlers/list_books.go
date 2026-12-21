package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

func (book *bookRepository) ListBooks(w http.ResponseWriter, r *http.Request) {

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

	var listReq listReq
	if err := json.NewDecoder(r.Body).Decode(&listReq); err != nil {
		if !errors.Is(err, io.EOF) {
			writeError(
				w,
				http.StatusBadRequest,
				badRequest,
				"error decoding rules of list",
			)
			return
		}
	}

	books, err := book.repo.ListBooks(
		r.Context(),
		listReq.toListRule(),
	)
	if err != nil {

		if errors.Is(err, context.Canceled) {
			return
		}
		log.Println("Error getting list of books:", err)
		writeError(
			w,
			http.StatusBadRequest,
			internal,
			"error while getting list",
		)
		return
	}

	if err = json.NewEncoder(w).Encode(books); err != nil {
		log.Println("Error encoding list:", err)
		writeError(
			w,
			http.StatusInternalServerError,
			encoding,
			"error encoding list",
		)
		return
	}
}

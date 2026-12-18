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
		http.Error(w, "Method not allowed", 405)
		return
	}

	var listReq ListReq
	if err := json.NewDecoder(r.Body).Decode(&listReq); err != nil {
		if !errors.Is(err, io.EOF) {
			http.Error(w, "Error decoding request", 400)
			return
		}
	}

	books, err := book.repo.ListBooks(
		r.Context(),
		listReq.toParams(),
	)
	if err != nil {

		if errors.Is(err, context.Canceled) {
			return
		}
		log.Println("Error getting list of books:", err)
		http.Error(w, "Wrong request", 400)
		return
	}

	if err = json.NewEncoder(w).Encode(books); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

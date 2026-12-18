package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func (book *bookRepository) ListBooks(w http.ResponseWriter, r *http.Request) {

	var listReq ListReq
	if err := json.NewDecoder(r.Body).Decode(&listReq); err != nil {
		http.Error(w, "Error decoding request", 400)
		return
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

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

type listReq struct {
	Genre  string `json:"genre"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

func (book *bookRepository) ListBooks(w http.ResponseWriter, r *http.Request) {

	var listReq listReq
	if err := json.NewDecoder(r.Body).Decode(&listReq); err != nil {
		http.Error(w, "Error decoding request", 400)
		return
	}

	books, err := book.repo.List(r.Context(), listReq.Genre)
	if err != nil {

		if errors.Is(err, context.Canceled) {
			return
		}
		log.Println("Error getting list books:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	books, err = httpapi.PaginateBooks(
		books, listReq.Limit, listReq.Offset,
	)
	if err != nil {
		log.Println("Error paginating:", err)
		http.Error(w, "Error paginating", 400)
		return
	}

	if err = json.NewEncoder(w).Encode(books); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

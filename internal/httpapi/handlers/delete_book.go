package handlers

import (
	"net/http"
	"strconv"
)

func (repo *bookRepository) DeleteBook(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		http.Error(w, "Method not allowed", 405)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Can't get id from url", 400)
		return
	}

	book, err := repo.repo.DeleteBook(r.Context(), id)
	if err != nil {

	}
}

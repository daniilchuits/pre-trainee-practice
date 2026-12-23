package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeleteBook(t *testing.T) {

	const bookID = 1

	record := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodDelete,
		fmt.Sprintf("/api/books/%d", bookID),
		nil,
	)
	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/books/{id}", repo.DeleteBook)

	mux.ServeHTTP(record, req)

	if record.Code != 204 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			204,
			record.Code,
			record.Body.String(),
		)
	}
	var got book
	if err := json.NewDecoder(record.Body).Decode(&got); err != nil {
		t.Fatalf(
			"Error decoding record: %v",
			err,
		)
	}

	want := book{
		ID:         1,
		AuthorID:   1,
		Title:      "1984",
		Year:       1949,
		Genre:      "fiction",
		PriceCents: 1250,
		Stock:      10,
	}
	if want != got {
		t.Errorf(
			"Unexpected book, want %v, got %v",
			want, got,
		)
	}
}

func TestDeleteBookUnfound(t *testing.T) {

	req := httptest.NewRequest(http.MethodDelete, "/api/books/99", nil)
	record := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/books/{id}", repo.DeleteBook)

	mux.ServeHTTP(record, req)

	if record.Code != 404 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			404,
			record.Code,
			record.Body.String(),
		)
	}
}

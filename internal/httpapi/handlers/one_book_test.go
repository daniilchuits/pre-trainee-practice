package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOneBook(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/books/1", nil)
	record := httptest.NewRecorder()

	repo := NewBookRepository()

	mux := http.NewServeMux() // without mux, the parametr {id} is empty
	mux.HandleFunc("/api/books/{id}", repo.OneBook)

	mux.ServeHTTP(record, req)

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
			"Unexpected response, want %v, got %v",
			want, got,
		)
	}
}

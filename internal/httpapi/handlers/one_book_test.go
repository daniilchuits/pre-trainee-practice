package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOneBookValid(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/books/1", nil)
	record := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux() // without mux, the parametr {id} is empty
	mux.HandleFunc("/api/books/{id}", repo.OneBook)

	mux.ServeHTTP(record, req)

	if record.Code != 200 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			200,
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
		ID:         2,
		AuthorID:   1,
		Title:      "Animal Farm",
		Year:       1945,
		Genre:      "fiction",
		PriceCents: 900,
		Stock:      5,
	}

	if want != got {
		t.Errorf(
			"Unexpected response, want %v, got %v",
			want, got,
		)
	}
}

func TestOneBookUnfound(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/books/99", nil)
	record := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/books/{id}", repo.OneBook)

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

func TestOneBookInvalid(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/books/abc", nil)
	record := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/books/{id}", repo.OneBook)

	mux.ServeHTTP(record, req)

	if record.Code != 400 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			400,
			record.Code,
			record.Body.String(),
		)
	}
}

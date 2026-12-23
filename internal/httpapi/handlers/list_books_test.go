package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListBooks(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	recorder := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()
	repo.ListBooks(recorder, req)

	var books []book
	if err := json.NewDecoder(recorder.Body).Decode(&books); err != nil {
		t.Fatalf(
			"Error decoding result: %v",
			err,
		)
	}

	if len(books) == 0 { //empty in-memory books storage is invalid
		t.Fatalf(
			"Unexpected len of in-memory books: %d",
			len(books),
		)
	}

	for idx, book := range books {
		if book.ID == 0 {
			t.Errorf(
				"Empty ID in books[%d]",
				idx,
			)
		}
	}
}

func TestOneBookBigLimit(t *testing.T) {

	limit := listReq{
		Limit: 999,
	}
	limitB, err := json.Marshal(limit)
	if err != nil {
		t.Fatalf(
			"Error marshaling limit: %v",
			err,
		)
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/books",
		bytes.NewBuffer(limitB),
	)
	record := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/books", repo.ListBooks)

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

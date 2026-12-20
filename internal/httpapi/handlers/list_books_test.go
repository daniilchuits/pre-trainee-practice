package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListBooks(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	recorder := httptest.NewRecorder()

	repo := NewBookRepository()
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

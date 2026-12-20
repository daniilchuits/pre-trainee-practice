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
	repo.OneBook(record, req)

	var book book
	if err := json.NewDecoder(record.Body).Decode(&book); err != nil {
		t.Fatalf(
			"Error decoding record: %v",
			err,
		)
	}
}

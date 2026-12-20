package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPutBook(t *testing.T) {

	putBook := book{
		AuthorID:   2,
		Title:      "posted book",
		Year:       2017,
		Genre:      "fictiombl4",
		PriceCents: 228,
		Stock:      1,
	}
	putBookB, err := json.Marshal(putBook)
	if err != nil {
		t.Fatalf(
			"Error marshaling: %v",
			err,
		)
	}

	record := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/books/1",
		bytes.NewBuffer(putBookB),
	)
	repo := NewBookRepository()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/books/{id}", repo.PutBook)

	mux.ServeHTTP(record, req)
}

package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPutBookValid(t *testing.T) {

	const bookID = 5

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
		fmt.Sprintf("/api/books/%d", bookID),
		bytes.NewBuffer(putBookB),
	)
	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/books/{id}", repo.PutBook)

	mux.ServeHTTP(record, req)

	if record.Code != http.StatusOK {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			http.StatusOK,
			record.Code,
			record.Body.String(),
		)
	}

	var got book
	if err = json.NewDecoder(record.Body).Decode(&got); err != nil {
		t.Fatalf(
			"Error decoding record: %v",
			err,
		)
	}

	gotID := got.ID
	got.ID = 0
	if gotID != bookID {
		t.Errorf(
			"Unexpected book's id, want %d, got %d",
			bookID, gotID,
		)
	}

	want := putBook
	if got != want {
		t.Errorf(
			"Unexpected record, want %v, got %v",
			want, got,
		)
	}
}

func TestPutBooksEmptyBody(t *testing.T) {

	putBook := book{}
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
		"/api/books/4",
		bytes.NewBuffer(putBookB),
	)
	repo := NewBookRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/books/{id}", repo.PutBook)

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

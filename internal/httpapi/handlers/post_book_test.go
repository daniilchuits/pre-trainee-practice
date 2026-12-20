package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostBook(t *testing.T) {

	postBook := book{
		AuthorID:   2,
		Title:      "posted book",
		Year:       2017,
		Genre:      "fictiombl4",
		PriceCents: 228,
		Stock:      1,
	}
	postBookB, err := json.Marshal(postBook)
	if err != nil {
		t.Fatalf(
			"Error marshaling: %v",
			err,
		)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/books",
		bytes.NewBuffer(postBookB),
	)
	record := httptest.NewRecorder()

	repo := NewBookRepository()
	repo.PostBook(record, req)

	var got book
	if err = json.NewDecoder(record.Body).Decode(&got); err != nil {
		t.Fatalf(
			"Error decoding result: %v",
			err,
		)
	}

	want := postBook
	want.ID = 9 // only works if len(in-memory.Books) == 8 by default
	if want != got {
		t.Errorf(
			"Unexpected record, want %v, got %v",
			want, got,
		)
	}
}

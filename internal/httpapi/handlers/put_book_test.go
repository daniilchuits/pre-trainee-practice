package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	wantIDStr := req.FormValue("id") // also add comparison with link's id
	wantID, err := strconv.Atoi(wantIDStr)
	if err != nil {
		t.Fatalf(
			"Error getting id from path: %v",
			err,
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
	if gotID != wantID {
		t.Errorf(
			"Unexpected book's id, want %d, got %d",
			wantID, gotID,
		)
	}
}

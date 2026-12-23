package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostBookValid(t *testing.T) {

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

	repo := NewBookRepositoryInMemory()
	repo.PostBook(record, req)

	var got book
	if err = json.NewDecoder(record.Body).Decode(&got); err != nil {
		t.Fatalf(
			"Error decoding result: %v",
			err,
		)
	}

	gotID := got.ID // save got.ID to future comparison
	got.ID = 0

	want := postBook

	if want != got {
		t.Errorf(
			"Unexpected record, want %v, got %v",
			want, got,
		)
	}
	if gotID <= 0 {
		t.Error(
			"Unexpected got.ID, got 0",
		)
	}
}

func TestPostBookEmptyBody(t *testing.T) {

	postBook := book{}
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

	repo := NewBookRepositoryInMemory()
	repo.PostBook(record, req)

	if record.Code != 400 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			400,
			record.Code,
			record.Body.String(),
		)
	}
}

func TestPostBookEmptyTitle(t *testing.T) {

	postBook := book{
		AuthorID: 2,
		// Title:      "posted book",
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

	repo := NewBookRepositoryInMemory()
	repo.PostBook(record, req)

	if record.Code != 400 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			400,
			record.Code,
			record.Body.String(),
		)
	}

}

func TestPostBookWithoutContentType(t *testing.T) {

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
	req.Header.Del("Content-Type")
	// without 'Content-Type'  json.NewDecoder will still
	// try to decode request to json
	record := httptest.NewRecorder()

	repo := NewBookRepositoryInMemory()
	repo.PostBook(record, req)

	if record.Code != 200 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			200,
			record.Code,
			record.Body.String(),
		)
	}
}

package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostOrderValid(t *testing.T) {

	record := httptest.NewRecorder()

	order := Order{
		CustomerID: 1,
	}
	orderB, err := json.Marshal(order)
	if err != nil {
		t.Fatalf(
			"Error marshaling order: %v",
			err,
		)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/orders",
		bytes.NewBuffer(orderB),
	)

	repo := NewOrderRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/orders", repo.PostOrder)

	mux.ServeHTTP(record, req)

	if record.Code != 201 {
		t.Fatalf(
			"Unexpected status code: want %d, got %d. Body: %s",
			201,
			record.Code,
			record.Body.String(),
		)
	}

	var got Order
	if err = json.NewDecoder(record.Body).Decode(&got); err != nil {
		t.Fatalf(
			"Error decoding record: %v",
			err,
		)
	}

	if got.ID <= 0 {
		t.Errorf(
			"Unexpected ID %d",
			got.ID,
		)
	}
	if got.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero")
	}
	if got.CustomerID != order.CustomerID {
		t.Errorf(
			"Unexpected customerID, want %d, got %d",
			order.CustomerID, got.CustomerID,
		)
	}
}

func TestPostOrderEmptyBody(t *testing.T) {

	order := Order{}
	orderB, err := json.Marshal(order)
	if err != nil {
		t.Fatalf(
			"Error marshaling order: %v",
			err,
		)
	}

	record := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/orders",
		bytes.NewBuffer(orderB),
	)

	repo := NewOrderRepositoryInMemory()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/orders", repo.PostOrder)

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

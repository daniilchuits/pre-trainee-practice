package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostOrder(t *testing.T) {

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

	repo := NewOrderRepository()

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
}

package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func (repo *orderRepository) PostOrder(w http.ResponseWriter, r *http.Request) {

	const maxBodySize = 1 << 20

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	defer r.Body.Close()

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", 405)
		return
	}

	w.WriteHeader(201)

	var order Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Error decoding request", 400)
		return
	}

	retOrder, err := repo.repo.PostOrder(r.Context(), order.toDomain())
	if err != nil {

		if errors.Is(err, httpapi.NullCustomerID) {
			http.Error(w, "Invalid customerID", 400)
			return
		} else if errors.Is(err, httpapi.NullCreatedAt) {
			http.Error(w, "Invalid created at", 400)
			return
		} else if errors.Is(err, httpapi.CustomerNotExists) {
			http.Error(w, "Order's customer does not exist", 404)
			return
		}
		log.Println("Error creating order:", err)
		http.Error(w, "Internal server error", 500)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPOrder(retOrder)); err != nil {
		http.Error(w, "Error encoding", 500)
		return
	}
}

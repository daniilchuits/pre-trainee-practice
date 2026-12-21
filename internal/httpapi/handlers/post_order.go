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
		writeError(
			w,
			http.StatusMethodNotAllowed,
			methodNotAllowed,
			"method is not allowed",
		)
		return
	}

	var order Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		writeError(
			w,
			400,
			decoding,
			"error decoding request",
		)
		return
	}

	retOrder, err := repo.repo.PostOrder(
		r.Context(),
		order.toDomain(),
	)
	if err != nil {

		if errors.Is(err, httpapi.NullCustomerID) {
			writeError(
				w,
				400,
				invalid,
				"customer not found",
			)
			return
		} else if errors.Is(err, httpapi.NullCreatedAt) {
			writeError(
				w,
				400,
				invalid,
				"zeo created_at",
			)
			return
		} else if errors.Is(err, httpapi.CustomerNotExists) {
			writeError(
				w,
				404,
				invalid,
				"customer not found",
			)
			return
		}
		log.Println("Error creating order:", err)
		writeError(
			w,
			500,
			internal,
			"internal server error while posting book",
		)
		return
	}

	if err = json.NewEncoder(w).Encode(backToHTTPOrder(retOrder)); err != nil {
		log.Println("Error while encoding:", err)
		writeError(
			w,
			500,
			encoding,
			"internal server error while encoding",
		)
		return
	}
	w.WriteHeader(201)
}

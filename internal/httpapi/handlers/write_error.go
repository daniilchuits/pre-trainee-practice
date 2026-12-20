package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeError(
	w http.ResponseWriter,
	statusCode int,
	code string,
	message string,
) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := errorResponse{
		Err: respError{
			Code:    code,
			Message: message,
		},
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("Error encoding error:", err)
		http.Error(w, "Internal error while encoding error", statusCode)
		return
	}

}

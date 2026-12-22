package handlers

import (
	"encoding/json"
	"net/http"
)

func Healthz(w http.ResponseWriter, r *http.Request) {
	msg := struct {
		Status string `json:"status"`
	}{
		Status: "ok",
	}

	if err := json.NewEncoder(w).Encode(msg); err != nil {
		writeError(
			w,
			500,
			encoding,
			"decoding status 'ok'",
		)
	}
}

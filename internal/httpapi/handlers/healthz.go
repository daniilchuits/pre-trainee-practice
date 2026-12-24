package handlers

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/daniilchuits/pre-trainee-practice/internal/httpapi"
)

func Healthz(w http.ResponseWriter, r *http.Request) {
	msg := struct {
		Status string `json:"status"`
	}{
		Status: "ok",
	}

	name, err := os.Hostname()
	if err != nil {
		WriteError(
			w,
			500,
			httpapi.Hostname,
			"error getting hostname",
		)
		return
	}

	w.Write([]byte(name + "\n"))

	if err := json.NewEncoder(w).Encode(msg); err != nil {
		WriteError(
			w,
			500,
			encoding,
			"decoding status 'ok'",
		)
	}
}

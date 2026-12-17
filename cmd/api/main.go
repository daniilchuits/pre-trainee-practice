package api

import (
	"errors"
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	if err := http.ListenAndServe(":8080", mux); err != nil {

		if !errors.Is(err, http.ErrServerClosed) {
			log.Panicln("Server error:", err)
		}
	}
}

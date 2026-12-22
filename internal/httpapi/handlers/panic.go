package handlers

import (
	"net/http"
	"os"
)

func HandlerPanic(w http.ResponseWriter, r *http.Request) {

	if os.Getenv("DEBUG_PANIC") == "1" {
		panic("paaaaaaaaaaaaaaaaaannnnnnnniiiiiiiiiiiiccccccccccccccc")
	}
}

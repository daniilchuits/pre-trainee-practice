package postgres

import (
	"log"
	"os"
)

func init() {

	if os.Getenv("DATABASE_URL") == "" {
		log.Panic("Empty 'DATABASE_URL' in .env")
	}
}

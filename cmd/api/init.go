package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func init() {

	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Panicln("'.env' is not loaded:", err)
		}
	}
}

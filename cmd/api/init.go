package main

import (
	"log"

	"github.com/joho/godotenv"
)

func init() {

	if err := godotenv.Load(); err != nil {
		log.Panicln("'.env' is not loaded:", err)
	}
}

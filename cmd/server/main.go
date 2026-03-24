package main

import (
	"log"

	"market-data-service/internal/app"
	"market-data-service/internal/config"
)

func main() {
	server := app.NewServer()
	cfg := config.New()

	log.Printf("starting server on :%s", cfg.HTTPPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

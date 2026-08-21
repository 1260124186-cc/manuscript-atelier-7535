package main

import (
	"log"
	"net/http"
	"os"

	"example.com/manuscript-atelier/internal/api"
)

func main() {
	address := os.Getenv("MANUSCRIPT_ATELIER_ADDR")
	if address == "" {
		address = ":8088"
	}
	application := api.NewApplication()
	if err := application.SeedDemonstration(); err != nil {
		log.Fatalf("seed demonstration: %v", err)
	}
	log.Printf("manuscript atelier listening on %s", address)
	if err := http.ListenAndServe(address, application.Handler()); err != nil {
		log.Fatal(err)
	}
}

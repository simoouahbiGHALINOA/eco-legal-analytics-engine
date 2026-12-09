package main

import (
	"log"
	"net/http"
	"os"

	"github.com/simoouahbiGHALINOA/eco-legal-analytics-engine/internal/analyticsengine"
)

func main() {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8080"
	}
	log.Printf("legal analytics engine listening on %s", address)
	log.Fatal(http.ListenAndServe(address, analyticsengine.Handler()))
}

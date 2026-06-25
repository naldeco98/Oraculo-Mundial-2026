package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	log.Println("Initializing FIFA World Cup 2026 Prediction Oracle...")

	// Start background updater to fetch data immediately and run predictions/simulations.
	// We will update every 3 minutes.
	StartStateUpdater(3 * time.Minute)

	port := 8080
	server := SetupHTTPServer(port)

	log.Printf("Prediction dashboard running at: http://0.0.0.0:%d (accessible from any IP)", port)
	log.Println("Press Ctrl+C to exit.")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

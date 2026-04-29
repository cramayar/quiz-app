package main

import (
	"fmt"
	"log"
	"net/http"

	"quiz-app/internal/handler"
)

const (
	Port = ":8080"
)

func main() {
	// Create router
	mux := http.NewServeMux()

	// Register handlers
	handler.RegisterHealthRoutes(mux)

	// Start server
	fmt.Printf("Server starting on %s\n", Port)
	log.Fatal(http.ListenAndServe(Port, mux))
}

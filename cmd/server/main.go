package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

const (
	Port = ":8080"
)

func main() {
	// Health endpoint
	http.HandleFunc("/health", healthHandler)

	// Start server
	fmt.Printf("Server starting on %s\n", Port)
	log.Fatal(http.ListenAndServe(Port, nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := map[string]string{
		"status":    "ok",
		"version":   "1.0.0",
		"timestamp": "2026-04-29T21:59:00Z",
	}

	// Send JSON response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

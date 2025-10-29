package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Create a new router
	r := mux.NewRouter()

	// Basic route
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Welcome to the Go REST API!")
	}).Methods("GET")

	// Start server
	fmt.Println("☑️ Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}

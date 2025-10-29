package main

import (
	"fmt"
	"net/http"
	

	"github.com/gorilla/mux"
)

func main(){
	// Create a new router
	r := mux.NewRouter()

	// Basic route
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Welcome to the Go REST API!")
	}).Methods("GET")


	fmt.Println("Hello From Go ✨")
}
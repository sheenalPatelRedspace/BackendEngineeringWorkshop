package main

import (
	"fmt"
	"log"
	"net/http"
)

func statusHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there, from server!")
}

func main() {

	http.HandleFunc("/status", statusHandler)
	port := ":7000"
	log.Printf("Starting server on %s", port)
	
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

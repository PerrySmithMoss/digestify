package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	log.Println("Server running on port 5570")
	err := http.ListenAndServe(":5570", mux)
	if err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

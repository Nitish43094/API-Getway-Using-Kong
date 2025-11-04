package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
}

func main() {
	http.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		response := Response{Message: "Hello from go API"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("GET /api/hii", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode("hello ji kese ho")
	})

	log.Println("Server runnging on posrt...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

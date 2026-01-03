package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// GET /hello
func helloGetHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Go GET API")
}

// POST /hello/post
func helloPostHandler(w http.ResponseWriter, r *http.Request) {
	type RequestBody struct {
		Name string `json:"name"`
	}

	var body RequestBody

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response := map[string]string{
		"message": "Hello " + body.Name,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/hello", helloGetHandler)
	http.HandleFunc("/hello/post", helloPostHandler)

	fmt.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}

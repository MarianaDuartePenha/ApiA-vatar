package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Avatar struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func listAvatars(w http.ResponseWriter, r *http.Request) {
	avatars := []Avatar{
		{ID: 1, Name: "Aang"},
		{ID: 2, Name: "Korra"},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(avatars)
}

func main() {
	http.HandleFunc("/health", health)
	http.HandleFunc("/avatars", listAvatars)

	log.Println("API rodando na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

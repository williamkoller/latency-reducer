package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Task struct {
	UserID int    `json:"user_id"`
	Action string `json:"action"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	var t Task
	json.NewDecoder(r.Body).Decode(&t)
	time.Sleep(200 * time.Millisecond)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("processed sync"))
}

func main() {
	http.HandleFunc("/task", handler)
	log.Println("Sync API rodando em :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

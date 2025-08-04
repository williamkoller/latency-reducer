package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type Task struct {
	UserID int    `json:"user_id"`
	Action string `json:"action"`
}

func main() {
	taskQueue := make(chan Task, 100000) // fila bem maior
	var wg sync.WaitGroup

	// 1000 workers (paralelismo extremo)
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for task := range taskQueue {
				processTask(id, task)
			}
		}(i)
	}

	http.HandleFunc("/task", func(w http.ResponseWriter, r *http.Request) {
		var t Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		select {
		case taskQueue <- t:
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte("✅ accepted\n"))
		default:
			log.Println("❗ Fila cheia – descartando")
			http.Error(w, "queue full", http.StatusTooManyRequests)
		}
	})

	log.Println("🚀 Servidor massivo ouvindo em :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func processTask(workerID int, task Task) {
	time.Sleep(10 * time.Millisecond) // reduzido para simular carga pesada em produção
	log.Printf("[Worker %d] ✅ Processou %+v\n", workerID, task)
}

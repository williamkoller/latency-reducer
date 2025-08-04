package queue

import (
	"log"
	"time"
)

type Task struct {
	UserID int    `json:"user_id"`
	Action string `json:"action"`
}

func StartWorkerPool(n int, queue <-chan Task) {
	for i := 0; i < n; i++ {
		go func(workerID int) {
			for task := range queue {
				time.Sleep(200 * time.Millisecond) // simula trabalho
				log.Printf("[Worker %d] processed %+v\n", workerID, task)
			}
		}(i)
	}
}

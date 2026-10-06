package main

import (
	"fmt"
	"sync"
	"time"
)

// единица работы для краулера
type Task struct {
	Group string
	URL   string
}

// резултаты конкретного воркера
type Result struct {
	Group    string
	Data     []byte
	Err      error
	WorkerID int
}

func worker(id int, tasks <-chan Task, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		fmt.Printf("Воркер %d взял задачу: группа %s\n", id, task.Group)
		time.Sleep(100 * time.Millisecond)
		res := Result{
			Group:    task.Group,
			Data:     []byte("html какие-то данные"),
			Err:      nil,
			WorkerID: id,
		}
		results <- res
	}

}

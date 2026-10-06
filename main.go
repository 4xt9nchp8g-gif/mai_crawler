package main

import (
	"fmt"
	"sync"
)

func main() {
	tasks := make(chan Task, 100)
	results := make(chan Result, 100)
	var wg sync.WaitGroup
	fmt.Printf("Каналы созданы: tasks cap=%d, results cap=%d\n", cap(tasks), cap(results))
	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go worker(i, tasks, results, &wg)
	}
	for i := 1; i <= 20; i++ {
		task := Task{
			Group: fmt.Sprintf("M8O-%d", i),
			URL:   fmt.Sprintf("https://mai.ru/schedule/%d", i),
		}
		tasks <- task
	}
	close(tasks)
	wg.Wait()
	close(results)
	count := 0
	for res := range results {
		count++
		fmt.Printf("Итог: группа %s обработана воркером %d\n", res.Group, res.WorkerID)
	}
	fmt.Printf("Успешно завершено! Обработано задач: %d\n", count)
}

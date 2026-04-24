package main

import (
	"context"
	"fmt"
	"myproject/producer"
	"myproject/worker"
	"sync/atomic"
	"time"
)

func main() {
	taskCount := 15
	workersNeed := 10
	secondsToWork := 2

	workers, workerCancel := context.WithTimeout(context.Background(), time.Duration(secondsToWork))
	defer workerCancel()

	taskChannel := producer.ProducerPool(taskCount)
	resultChannel := worker.WorkerPool(workers, taskChannel, workersNeed, 5)

	var taskWithErr atomic.Int64
	var taskWithoutErr atomic.Int64

	for v := range resultChannel {
		status := "Успех"
		if v.Err != nil {
			status = "Ошибка"
			taskWithErr.Add(1)
		} else {
			taskWithoutErr.Add(1)
		}
		fmt.Printf("Статус задачи №%v - %v\n", v.Id, status)
	}

	fmt.Printf("\nВсего запросов: %v\n", taskCount)
	fmt.Println("Успели обработать за", secondsToWork, "секунды:", taskWithoutErr.Load()+taskWithErr.Load(), "запросов")
	fmt.Println("Успешных запросов:", taskWithoutErr.Load())
	fmt.Println("Запросов с ошибками:", taskWithErr.Load())
}

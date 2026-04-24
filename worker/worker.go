package worker

import (
	"context"
	"fmt"
	"math/rand"
	"myproject/producer"
	"sync"
	"time"
)

func worker(ctx context.Context, taskChannel chan producer.Task, resultChannel chan producer.Task, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case task, ok := <-taskChannel:
			if !ok {
				return
			}
			time.Sleep(time.Millisecond * 100 * time.Duration(1+rand.Intn(4)))
			if 1+rand.Intn(9) == 1 {
				task.Err = fmt.Errorf("Ошибка")
			}
			select {
			case <-ctx.Done():
				return
			case resultChannel <- task:
			}
		}
	}
}

func WorkerPool(ctx context.Context, taskChannel chan producer.Task, workersNeed int, bufferSize int) chan producer.Task {
	resultChannel := make(chan producer.Task, bufferSize)
	wg := &sync.WaitGroup{}

	for i := 1; i <= workersNeed; i++ {
		wg.Add(1)
		go worker(ctx, taskChannel, resultChannel, wg)
	}

	go func() {
		wg.Wait()
		close(resultChannel)
	}()
	return resultChannel
}

# Concurrent Task Processor (Go)

## Overview

This project is a **concurrent task processing system** written in Go.
It demonstrates real-world patterns used in backend development:

* Worker Pool
* Context cancellation (graceful shutdown)
* Channel-based pipelines
* Backpressure handling
* Atomic counters for metrics

The system simulates processing tasks under time constraints and collects execution statistics.

---

## Features

* **Worker Pool** — configurable number of workers
* **Timeout control** — tasks are processed within a limited time window
* **Task pipeline** — Producer → Workers → Result Collector
* **Error simulation** — random task failures
* **Metrics collection** — success / failure counters
* **Safe concurrency** — no data races (`-race` verified)

---

## Architecture

```
Producer → taskChannel → WorkerPool → resultChannel → main (collector)
```

### Components:

* **Producer**

  * Generates tasks
  * Sends them into the pipeline

* **Worker Pool**

  * Processes tasks concurrently
  * Respects context cancellation
  * Sends results to output channel

* **Main (Collector)**

  * Consumes results
  * Aggregates metrics
  * Prints execution summary

---

## How It Works

1. System generates `N` tasks
2. `K` workers process tasks concurrently
3. Each task:

   * takes random time (100–400ms)
   * may fail randomly
4. System runs for a fixed duration (timeout)
5. Remaining tasks are discarded after timeout
6. Final statistics are printed

---

## Run the Project

```bash
go run main.go
```

---

## Example Output

```
Статус задачи №5 - Ошибка
Статус задачи №9 - Успех
...

Всего запросов: 15
Успели обработать за 2 секунды: 12 запросов
Успешных запросов: 10
Запросов с ошибками: 2
```

---

## Key Concepts Demonstrated

### 1. Context Cancellation

Workers stop gracefully when timeout is reached:

```go
select {
case <-ctx.Done():
    return
}
```

---

### 2. Safe Channel Communication

```go
select {
case <-ctx.Done():
    return
case resultChannel <- task:
}
```

Prevents blocking and supports cancellation.

---

### 3. Worker Synchronization

* `sync.WaitGroup` ensures all workers finish before closing result channel

---

### 4. Atomic Metrics

```go
var taskWithErr atomic.Int64
```

Used for lock-free, thread-safe counters.

---

## Limitations / Future Improvements

* No dynamic scaling of workers
* Producer does not respect context cancellation
* No retry mechanism for failed tasks
* No rate limiting
* No persistent storage

---

## Possible Improvements

* Add **semaphore** to limit concurrent execution
* Implement **graceful shutdown for producer**
* Add **retry logic**
* Add **logging (slog / zap)**
* Expose metrics via **HTTP API**
* Add **benchmarking**

---

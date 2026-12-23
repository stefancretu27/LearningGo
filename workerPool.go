package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Results[T any] struct {
	err    error
	result T
}

type WorkerPool[T any] struct {
	num_workers uint16
	ctx         context.Context
	jobs        chan T
	results     chan Results[T]
	wg          sync.WaitGroup
}

func NewWorkerPool[T any](ctx context.Context, num_workers uint16, num_jobs uint16) *WorkerPool[T] {
	return &WorkerPool[T]{
		num_workers: num_workers,
		ctx:         ctx,
		jobs:        make(chan T, num_jobs),
		results:     make(chan Results[T], num_jobs),
	}
}

func (wp *WorkerPool[T]) consumeJobs() {
	for idx := range wp.num_workers {
		wp.wg.Go(func() {
			fmt.Println("Spawned worker:", idx)
			// 1. Loop continuously until wp.jobs is closed and empty
			for val := range wp.jobs {
				select {
				case <-wp.ctx.Done():
					fmt.Printf("Worker %d cancelled: %v\n", idx, wp.ctx.Err())
					return
				case <-time.After(1 * time.Second): // Simulate cancellable work
					fmt.Println("Worker:", idx, "sending result for", val)
					wp.results <- Results[T]{
						err:    nil,
						result: val,
					}
				}
			}
		})

	}
}

// Send jobs in the dedicated channel, using a type switch that asserts on a locally created instance to probe it's type.
func (wp *WorkerPool[T]) sendJobs() {
	//close jobs channel after sending all jobs
	defer close(wp.jobs)
	var probeVal T

	// Go's type switch loses the concrete type when multiple types are listed in a single case, turning assertedVal into any
	switch assertedVal := any(probeVal).(type) {
	case int:
		for idx := range cap(wp.jobs) {
			// Go's type checker does not narrow generic type parameters inside a type switch => convert back to T
			wp.jobs <- any(assertedVal + idx).(T)
		}
	case string:
		for _ = range cap(wp.jobs) {
			wp.jobs <- probeVal
		}
	}

}

// Wait for all jobs to finish, then read results from channel, closing it in the end
func (wp *WorkerPool[T]) readValues() {
	/*
	Deadlock risk when num_jobs > cap(wp.results)
	In readValues(), you call wp.wg.Wait() before reading anything from wp.results.
	If wg.Wait is called before reading from results chan only works because results has a buffer size equal to num_jobs (8). 
	If you ever change results to a smaller buffer (or if workers emit multiple results per job), all workers will block trying to send to a full wp.results channel, 
	while readValues() blocks waiting for wp.wg.Wait()—causing a classic deadlock.
    Close wp.results inside a separate goroutine right after wp.wg.Wait(), and range over wp.results concurrently while workers are running.
	*/
	// 2. Close wp.results asynchronously once all workers finish
	go func() {
		wp.wg.Wait()
		close(wp.results)
	}()

	// 3. Drain results concurrently so workers never block on a full channel
	idx := 0
	for res := range wp.results {
		fmt.Println("Read result:", idx, res.err, res.result)
		idx++
	}
}



package main

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

type Results[T any] struct {
	result T
	err    error
}

type WorkerPool[T any] struct {
	num_workers uint16
	jobs        chan T
	results     chan Results[T]
	wg          sync.WaitGroup
}

func NewWorkerPool[T any](num_jobs, num_workers uint16) *WorkerPool[T] {
	return &WorkerPool[T]{
		num_workers: num_workers,
		jobs:        make(chan T, num_jobs),
		results:     make(chan Results[T], num_jobs/2),
		wg:          sync.WaitGroup{},
	}
}

func (wp *WorkerPool[T]) sendJobs(ctx context.Context) {
	defer close(wp.jobs)
	select {
	case <-ctx.Done():
		fmt.Println("[sendJobs] context error:", ctx.Err())
		return
	default:
		// Instantiate type T to use the instance as probe value for switch type, to send data according to the underlying type
		var probeVal T

		// Convert the probe value to interface, so it can extract the underlying type in switch
		switch assertedVal := any(probeVal).(type) {
		case int:
			for idx := range cap(wp.jobs) {
				select {
				case <-ctx.Done():
					fmt.Println("[launchWorkers] context error:", ctx.Err())
					return
				default:
					wp.jobs <- any(assertedVal + idx).(T)
				}
			}
		case string:
			assertedVal = "asserted value from probe value of type T"
			for idx := range cap(wp.jobs) {
				select {
				case <-ctx.Done():
					fmt.Println("[launchWorkers] context error:", ctx.Err())
					return
				default:
					wp.jobs <- any(assertedVal + strconv.Itoa(idx)).(T)
				}
			}
		}
	}
}

func (wp *WorkerPool[T]) readResults(ctx context.Context) {
	select {
	case <-ctx.Done():
		fmt.Println("[receiveData] context error:", ctx.Err())
		return
	default:
		//Wait for all workers to finish and schedule channels closure safely afterwards. Especially needed when jobs and receive chans have different sizes.
		// If jobs are pushed onto jobs dynamically (like incoming HTTP requests) until a shutdown signal occurs, the total count numJobs isn't known upfront.
		// So, WaitGroup is done asynch to close chan to ensure immediate exit: readResults receives ok == false, withotu hitting ctx timeout.
		// Safe backpressure for any buffer size: Even if results has a buffer of 0 (unbuffered) or 1, readResults drains it concurrently while wp.wg.Wait() 
		// waits in its own goroutine, preventing any buffer-full deadlocks.
		go func() {
			once := sync.Once{}
			once.Do(func() {
				fmt.Println("[receiveData] Launched monitoring goroutine")
			})
			wp.wg.Wait()
			defer close(wp.results)
		}()

		//then access results
		for {
			select {
			case <-ctx.Done():
				fmt.Println("[receiveData] context error:", ctx.Err())
				return
			case res, ok := <-wp.results:
				if ok {
					fmt.Println("[receiveData] Received:", res.result, res.err)
				} else {
					fmt.Println("[receiveData] no more values were received")
					return
				}
			}
		}
	}
}

func (wp *WorkerPool[T]) launchWorkers(ctx context.Context) {
	for idx := range wp.num_workers {
		select {
		case <-ctx.Done():
			fmt.Println("[launchWorkers] context error:", ctx.Err())
			return
		default:
			wp.wg.Go(func() {
				fmt.Println("[launchWorkers] Launched worker:", idx)
				//Iterate through the jobs channel to access any available job. As more workers are spawned, the channel isn't drained by one goroutine
				for job := range wp.jobs {
					select {
					case <-ctx.Done():
						fmt.Println("[launchWorkers] context error:", ctx.Err())
						return
					default:
						fmt.Println("[launchWorkers] worker", idx, "received job", job)
						//Simulate further work
						time.Sleep(1 * time.Second)
						//Send result
						wp.results <- Results[T]{
							result: job,
							err:    nil,
						}
					}
				}
			})
		}
	}
}

func main() {
	const num_workers = 4
	const num_jobs = 11
	wp := NewWorkerPool[int](num_jobs, num_workers)

	ctx, cfn := context.WithTimeout(context.Background(), 5*time.Second)
	defer cfn()

	// Firstly launch worker goroutines which will block on receiving on jobs chan
	wp.launchWorkers(ctx)

	// Secondly, send the jobs
	wp.sendJobs(ctx)

	//Finally, read results
	wp.readResults(ctx)

}

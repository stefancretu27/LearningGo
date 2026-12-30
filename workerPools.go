package main

import (
	"context"
	"fmt"
	"strconv"
	"time"
	"sync"
)
/*
* Worker pool:
* - it is a pattern which aims at limiting the number of concurrent tasks/workers (goroutines) to prevent the system's resources overwhelming.
* - it is beneficial when dealing with:
*		> I/O bound tasks: that read from disk or network sockets
*		> CPU bound tasks: that require significant CPU resources
*		> rate limiting: controlling the rate at which the tasks are processed
*		> protect downstream: against bottlenecks, for instance when each DB request creates a DB connection => cap simultaneous access
* - implementation-wise, it involves creating a fixed number of workers (goroutines), each having the same implementation and processing jobs
* from a shared job queue (jobs channel), sending the results to a results shared queue (channel). The workers count < jobs count, whereas 
* results count <= jobs_count. 
* - core components
*		(1) Jobs queue: used by any worker to receive jobs on it. Implementation-wise it is a buffered channel whose buffer size > workers count.
* Each worker iterates over it, but doesn't drain the queue, as more workers wait on receiving on it concurrently, hence consume one value at a time.
* Once a value is retrieved, then erased from the queue, it is processed and during the processing time, another worker can pull the next value.
* This pattern maps M jobs : N workers, where M > N
*		(2) Results queue: used to receive the results on. Also shared by each worker, that writes on it concurrently. Implementtaion-wise, it is a
* buffered channel whose buffer size <= jobs capacity. When results_count < jobs_count, as in fan-in, the workers require async waiting (wait group))
*		(3) Wait Group: synchronize joining/waiting for all workers, so the results queue can be closed. Normally, the waiting is done asynchronously,
* on the receiving side, as the receiving queue is not closed on sender side, so it shouldn't block for waiting on all workers before receiving the data,
* which must be read/pulled from queue as soon as it is ready
*		(4) worker pool: optionally a struct/class encapsualting the above entities, plus jobs, results and workers counts. 
* Eventually, exposes the pool behaviors as interface.
*/

/*
* Simplistic worker pool
*/
//Define a worker func which is executed asynchronously, in multiple concurrent instances, sharing jobs and results channels
func worker(id int, jobs <-chan int, results chan<-int) {
	fmt.Println("[worker] send ", len(jobs), "jobs")
	for job := range jobs {
		// Simulate some work
		time.Sleep(1*time.Second)
		results <- job *2 +1
	}
}

func simpleWorkerPoolFlow() {
	fmt.Println("Starting simpleWorkerPoolFlow...")
	const num_jobs = 8
	const num_workers = 3

	jobs := make(chan int, num_jobs)
	results := make(chan int, num_jobs)

	fmt.Println("Start", num_workers, " workers")
	for idx := range num_workers {
		go worker(idx, jobs, results)
	}
	fmt.Println("Send jobs")
	for idx:=0; idx<cap(jobs); idx++{
		jobs <-idx
	}

	fmt.Println("Receive results using indexed loop instead for...range, as the recv channel is closed after receiving, not on sender side => prevent deadlock")
	for idx :=0; idx < num_jobs; idx++{
		val := <- results
		fmt.Println(val)
	}

	fmt.Println("Finished simpleWorkerPoolFlow")
}

/*
* Worker pool with wait group and internal implementation encapsulated in a struct, whose behavior is exposed via interface
*/

type WorkerPool interface {
	LaunchWorkers(context.Context)
	SendJobs(context.Context)
	ReceiveResults(context.Context)
}

type Results[T any] struct {
	res T
	err error
}

type workerPoolImpl[T any] struct {
	wg sync.WaitGroup
	jobs chan T
	results chan Results[T]
	num_workers uint16
}

func NewWorkerPool[T any](num_workers, num_jobs uint16) WorkerPool {
	return &workerPoolImpl[T]{
		wg: sync.WaitGroup{},
		jobs: make(chan T, num_jobs),
		results: make(chan Results[T], num_jobs),
		num_workers: num_workers,
	}
}

func (wp *workerPoolImpl[T]) LaunchWorkers(ctx context.Context) {
	// Iterate over the workers count and check ctx at each iteration, returning if done.
	// Otherwise, read the received jobs on the channel and send the results over the results channel
	for idx := range wp.num_workers {
		select {
		case <-ctx.Done():
			fmt.Println("[LaunchWorkers] context done with error:", ctx.Err(), "workerId:", idx)
			return
		default:
			// Launch each worker asynchronously, using the WaitGroup encapsulated in workerPoolImpl
			wp.wg.Go(func(){
			for job := range wp.jobs{
				fmt.Println("[LaunchWorkers] received job", job, "workerId:", idx)
				time.Sleep(1*time.Second)
				wp.results <- Results[T]{
					res: job,
					err: nil,
					}
				}
			})
		}
	}
}

func (wp *workerPoolImpl[T]) SendJobs(ctx context.Context) {
	defer close(wp.jobs)

	//Instantiate the template type, so the instance can be used in switch-type to retrieve the underlying type and send values based on it
	var probeVal T

	switch assertedVal := any(probeVal).(type) {
	case int:
		for idx := 0; idx < cap(wp.jobs); idx++ {
			select {
			case <-ctx.Done():
				fmt.Println("[SendJobs] context done with error:", ctx.Err())
				return
			default:
				//Perform the integer operation on assertedVal whose type is known, then convert it to any to assert it to T.
				// It is neecssary to send values whose type is T, as it is the chan type and it is agnostic of the underlying type
				wp.jobs <- any(assertedVal + idx).(T)
			}
		}
	case string:
		for idx := 0; idx < cap(wp.jobs); idx++ {
			select {
			case <-ctx.Done():
				fmt.Println("[SendJobs] context done with error:", ctx.Err())
				return
			default:
				//Perform the string operation on assertedVal whose type is known, then convert it to any to assert it to T.
				// It is neecssary to send values whose type is T, as it is the chan type and it is agnostic of the underlying type
				wp.jobs <- any(assertedVal + strconv.Itoa(idx)).(T)
			}
		}
	case bool:
		for idx := 0; idx < cap(wp.jobs); idx++ {
			select {
			case <-ctx.Done():
				fmt.Println("[SendJobs] context done with error:", ctx.Err())
				return
			default:
				wp.jobs <- probeVal //any(assertedVal).(T)
			}
		}
	}
}

func (wp *workerPoolImpl[T]) ReceiveResults(ctx context.Context) {
	// Wait for workers asynch, then safely close the receive channel
	// The asynch wait is necessary especially if the receive chan buff size < jobs chan buf size, in which case the synch waiting
	// leads to deadlock as no all workers can finish before results channel is drained => the results must be read as soon as they are ready
	go func() {
		once := sync.Once{}
		once.Do(func(){
			fmt.Println("[ReceiveResults] Launched monitoring goroutine")
		})
		// Wait all workers to finish
		wp.wg.Wait()
		// Safely close results chan
		close(wp.results)
	}()

	// Synchronously read the results, each one being read as soon as it is received 
	for {
		select {
		case <-ctx.Done():
			fmt.Println("[ReceiveResults] context done with error:", ctx.Err())
			return
		case val, ok:= <-wp.results:
			if ok {
				fmt.Println("[ReceiveResults] received data:", val.res, val.err)
			}else {
				fmt.Println("[ReceiveResults] no more values were received")
				return
			}

		}
	}
}

func WorkerPools() {
	simpleWorkerPoolFlow()
	const num_jobs = 11
	const num_workers = 4
	wpInt := NewWorkerPool[int](num_workers, num_jobs)
	ctx, cfn := context.WithTimeout(context.Background(), 5*time.Second)
	defer cfn()

	//Start all workers to wait for jobs
	wpInt.LaunchWorkers(ctx)

	//Then send jobs using the internal jobs channel. Each worker will process one job at a time
	wpInt.SendJobs(ctx)

	//Finally, read results
	wpInt.ReceiveResults(ctx)
}
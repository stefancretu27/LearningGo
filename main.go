package main

/*
* In Go, go build produces a static library archive (!<arch>) instead of an executable in two common cases:
* 1. Your package is not package main: For example, package workerpool or package learningGo compiles into a non-executable .a archive.
* 2. You have no func main(): Even with package main, missing a main() entry point or building a non-main directory with -o outputs an archive file instead of an executable binary.
*/

import (
	"context"
	"time"
)


func main(){
	/*GoRuntimeAndGoroutines() 
	Interfaces()
	AboutContext()
	Channels()
	SynchMechanisms()
	*/

	/*
	* Worker pool implementations
	*/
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

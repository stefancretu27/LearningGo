package go_didactical_apps

func main(){
	GoRuntimeAndGoroutines() 
	Interfaces()
	AboutContext()
	Channels()
	SynchMechanisms()

	//worker pool
	ctx, cfn := context.WithTimeout(context.Background(), 5*time.Second)
	defer cfn()
	wp := NewWorkerPool[int](ctx, 5, 8)

	// launch workers
	wp.consumeJobs()
	// send jobs
	wp.sendJobs()
	//read results
	wp.readValues()
}

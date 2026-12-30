package main

/*
* In Go, go build produces a static library archive (!<arch>) instead of an executable in two common cases:
* 1. Your package is not package main: For example, package workerpool or package learningGo compiles into a non-executable .a archive.
* 2. You have no func main(): Even with package main, missing a main() entry point or building a non-main directory with -o outputs an archive file instead of an executable binary.
*/


func main(){
	Channels()
	WorkerPools()

	/*GoRuntimeAndGoroutines() 
	Interfaces()
	AboutContext()
	
	SynchMechanisms()
	*/




}

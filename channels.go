package main

import (
	"time"
	"fmt"
	"sync/atomic"
	"sync"
)
/*
* 1. Channels:
*	- act like a thread-safe (entail synchronized read-write), typed (all elements have same type) FIFO queue, used for goroutines communication
*   - can be perceived as producer-consumer thread-safe pipes 
*	- allow to send and receive data between goroutines. The FIFO behavior is tangled with when multiple consumers/producers are involved, 
* due to scheduling. 
*	- receiving from a channel means a value is read/removed/pulled from it, whereas sending to a channel involves pushing/writing a value to it
*	
*	1.1. Closing channels: 
*		- a channel is reusable until it is closed. Only the sender must close it. After it is closed, another chan can be allocated into that channel 
* variable, as the previous is deallocated. 
*		- there is no need to close a channel unless it is desired to signal that no more values will be sent. 
* 		- channels can remain open indefinitely, finally being GC'ed. Channels used by multiple senders shouldn't be closed
*   
*	1.2 Allocation: 
*		- a chan is allocated on Go process heap, thus being possible to be shared/accessed by multiple goroutines. The Go heap is managed by Go runtime
* and Go GC, obtaining memory from OS process using mmap 
*
*	1.3 Underlying implementation: 
*		- uses shared memory concept, doesn't rely on OS pipes. The synchronization is done using a mutex, which is not
* sync.Mutex. The implementation struct:
*		type hchan struct {
*			qcount    	uint				// number of currently buffered elements = len(chan)
*			dataqsize 	uint				// buffer total capacity = cap(chan)
*			buf 		unsafe.Pointer		// pointer to circular buffer
*			elemsize 	uint16				// the byte size of a single channel element, regardless of whether the channel is buffered or unbuffered.
*			closed 		uint32				// boolean flag (0 for open, 1 for closed), tracks whether close(ch) has been called on the channel.
*			recvq		waitq				// FIFO doubly linked list (waitq) of blocked goroutines waiting to receive a value from the channel.
*			sendq		waitq				// FIFO doubly linked list (waitq) of blocked goroutines waiting to send a value to the channel.
*			lock        mutex				// protects queues, closed state, qcount
*		}
*
*	1.4 Synchronization steps:
*		(1) a goroutine attempts to read from/write to chan
*		(2) the runtime acquires channel internal mutex
*		(3) if the operation can be completed, the value is transferred
*		(4) otherwise, the runtime places the goroutines in recvq/sendq of that channel
*		(5) the goroutine is parked, using runtime scheduler. It does not block the undelrying thread, which can have another goroutine mapped to it
*		(6) the gorotuine is made runnable again, mutex is released
*
* 2. Unbuffered channels:
*	- declaration: var unbufChan chan
*	- declaration + allocation: unbufChan := make(chan int)
*	- only one value is in transit at a time => it has no circular buffer (nil), qcount, dataqsize (zeroed)
*	- the sender blocks until the receiver reads the value => tight coordination between goroutines, involving synchronous communication as the 
* value is directly copied from sender's memory into the receiver's
*	- no explicit buffer is allocated, as they require a concurrent receiver
*	- indefinite for loop with if+ret status can be used to determine for a value's receiving
*		for {
*           if data, ok := <-recvChan; ok {
*			 use_val
*			} else {
*              return
*           }
*       }
*
* 3. Buffered channels
*	- no simple declaration is possible, as the underlying buffer must be allocated, hence it is required to specify its capacity 
*	- declaration + allocation: bufChan := make(chan int, bufSize)
*	- low coupling of producer and consumer => asynch communication, as the synchronization takes place when the buffer is full/empty
*	- the sender blocks when the buffer is full, waiting for at least a value to be read
*	- whereas the receiver blocks when the buffer is empty, thus waiting for a value to be sent
*	- as the values are stored in an internal buffer, the buf chan doesn't require a receiver to exist when sending
*	- range for can be used over receiving buffered channel, to read data until the sender explicitly closes it
*		for val := range recvChan -> value is received
*	- If the sender stops sending but doesn't close the channel, receivers will block when trying to read from an empty channel.
*	This can lead to goroutine leaks if receivers are waiting forever.
*
* 4. "select"
*	- is like a switch case for channels, allowing a goroutine to wait on multiple channels operations. Can be same channel, or multiple channels
*	- the select chooses only one case: the first one that is ready. If multiple cases are ready at the same time, one is chosen randomly.
*	- it blocks if no case is ready.
*	- use select with case for timeout ( <-time.After(timeout)) to avoid waiting forever (blocking). If value is available within that time, this case won't be executed
*	- use select with default case to avoid waiting forever (blocking). Executed if no other case is ready.
*/

// Show how a channel can be reused for bidirectional communication, in the same select, of a goroutine. 
func ReuseChan(reusedChan chan int, idx int) {
	duration := time.Second * time.Duration(idx)
	time.Sleep(duration)
	select {
	case val := <-reusedChan:
		fmt.Println("[ReuseChan]",idx, "Recv from reused chan:", val)
	case reusedChan <- idx:
		fmt.Println("[ReuseChan]", idx, "Sent to reused chan:", idx)
	}
}

// Close send chan to prevent receiver from blocking + range over bufchan upon receiving
func ProducerBufChan(sendChan chan<- int) {
	for idx := range cap(sendChan) {
		sendChan <- idx + 1
	}
	close(sendChan)
}

func ConsumerBufChan(recvChan <-chan int) {
	for val := range recvChan {
		fmt.Println("[ConsumerBufChan]:", val)
	}
}

// Use indefinite for loop, if and ret status upon receiving to determine whena  value is received on unbuf channel
func ProducerUnbufChan(sendChan chan<- int) {
	len := 7
	for idx := range len {
		sendChan <- idx
	}

	close(sendChan)
}

func ConsumerUnbufChan(recvChan <-chan int) {
	for {
		if data, ok := <-recvChan; ok {
			fmt.Println("[ConsumerUnbufChan]", data)
		} else {
			fmt.Println("[ConsumerUnbufChan] closed channel")
			return
		}
	}
}

// Simulate a wroker pool, using multiple producers (goroutines) and a a consumer, also launched asynch
func ProducersConsumerUnbufChan() {
	type Data struct {
		producerId int
		element int
	}

	const producersNo int = 3
	const elementsNo int = 5
	unbufChan := make(chan Data)

	var wg sync.WaitGroup
	wg.Add(producersNo + 1)

	var goroutinesCounter atomic.Int32
	// Asynch launch producers, each writing a single item to unbuf chan => require a receiver to be ready for receive
	for idx := 0; idx < producersNo; idx++ {
		go func(index int) {
			defer wg.Done()
			for idy := 0; idy < elementsNo; idy++ {
				unbufChan <- Data{
					producerId: idx,
					element: idy,
				}
			}

			fmt.Println("[ProducersConsumerUnbufChan] Sent data in goroutine: ", index)
			// atomically track running goroutines count, when launched
			goroutinesCounter.Add(1)
			// Close channel when reaching the max cap for producers, allowing the receiver to gracefully stop receiving
			if goroutinesCounter.Load() == int32(producersNo) {
				fmt.Println("[ProducersConsumerUnbufChan] close channel")
				close(unbufChan)
			}
		}(idx)

	}

	go func() {
		defer wg.Done()
		for {
			select {
			case val, isOpen := <-unbufChan:
				if isOpen {
					fmt.Println("[ProducersConsumerUnbufChan] received Data{producerId, element}: ", val)
				} else {
					fmt.Println("[ProducersConsumerUnbufChan] channel is closed")
					return
				}
			}
		}
	}()

	wg.Wait()
}

func FizzBuzzSender(send chan<- string, no uint16) {
	fmt.Println("[FizzBuzzSender]", no)
	switch no {
	case 15:
		send <-"fizzbuzz"
	case 3:
		send <- "fizz"
	case 5:
		send <- "buzz"
	}
}

func ReceiveOnChan[T any](recvChan <-chan T, recvCase string) {
	switch recvCase {
	case "for...range":
		// 1. Use for...range loop when standard consumer reading all items until the sender closes the channel. Used tipically when 1 producer is involved.
		// Loops forever if the sender doesn't close the channel leading to deadlock.
		for value := range recvChan {
			fmt.Println("[ReceiveOnChan][for...range]:", value)
		}
	case "indexed for loop":
		// 2. Indexed for loop knows exactly how many elemnts will receive and stop when exact count N is reached. Use case: collecting a known batch 
		// size without needing to close the channel. Fan-out/fan-in patterns, worker pools, where you spawn n goroutines that each send one result 
		// back on a shared channel, allowing you to collect all n responses without managing channel closure. 
		for idx:=0; idx < cap(recvChan); idx++{
			//Receive each value, one per iteration
			value := <- recvChan
			fmt.Println("[ReceiveOnChan][indexed for loop]:", value)
		}
    case "indefinite for loop + if value,ok":
		// 3. Indefinite for loop acts like a for...range but uses the pair {value, rceiveStatus} returned when reading from a channel to determine
		// if a value was received, then performing certain actions/customizations when values are not received anymore.
		// Use case: Reading until close when you also want to distinguish zero-values from closed state or break early.
		for {
			if value, ok := <-recvChan; ok {
				fmt.Println("[ReceiveOnChan][indefinite for loop + if value,ok]:", value)
			} else {
				fmt.Println("[ReceiveOnChan][indefinite for loop + if value,ok] return")
				return
			}
		}
	case "indefinite for loop + if value,ok + select":
		// 4. Indefinite for loop acts like a for...range but uses the pair {value, rceiveStatus} returned when reading from a channel to determine
		// if a value was received, then performing certain actions/customizations when values are not received anymore. Production services requiring
		// graceful shutdown (ctx.Done()), per-message timeouts (time.After), merging multiple input channels, or non-blocking reads via a default branch
		// Use case: Multiplexing multiple channels, handling cancellation, or non-blocking polling
		// Extra from the above: uses context or timeout to exit, not relying solely on sender closing the chan
		for {
			select {
			case value, ok := <-recvChan:
					if ok {
						fmt.Println("[ReceiveOnChan][indefinite for loop + if value,ok + select]:", value)
					} else {
						fmt.Println("[ReceiveOnChan][indefinite for loop + if value,ok + select] return")
						return
					}
				case <-time.After(2*time.Second):
					fmt.Println("[ReceiveOnChan][indefinite for loop + if value,ok + select] return after 2s")
					return
			}
		}
	}
}

func ProducersConsumerBufChan(consumerType string, closeChan bool) {
	bufStringChan := make(chan string, 3)
	wg := sync.WaitGroup{}

	if closeChan {
		wg.Go(func(){
			FizzBuzzSender(bufStringChan, 5)
		})
		wg.Go(func(){
			FizzBuzzSender(bufStringChan, 3)
		})
		wg.Go(func(){
			FizzBuzzSender(bufStringChan, 15)
		})
		// Async wait for producer goroutines then close the channel
		go func(){
			wg.Wait()
			close(bufStringChan)
			fmt.Println("[ProducersConsumerBufChan] closed chan")
		}()
	} else {
		wg.Go(func(){
			FizzBuzzSender(bufStringChan, 5)
		})
		wg.Go(func(){
			FizzBuzzSender(bufStringChan, 3)
		})
		wg.Go(func(){
			FizzBuzzSender(bufStringChan, 15)
		})
		wg.Wait()
	}
	ReceiveOnChan[string](bufStringChan, consumerType)

	wg.Wait()
}

func Channels() {
	//channel declaration. At this point it can be buffered or unbuffered, as this is determined upon allocation time
	var unbufChan chan int
	unbufChan = make(chan int)
	// Unbuffered channel basic usage: asynchronously write a single value to it
	go func() {
		unbufChan <- 42
	}()
	// Receive data asynch, in the launching goroutine
	val := <-unbufChan
	fmt.Println("Recv from unbufChan: ", val)

	// Buffered channels cannot be declared without allocating them
	bufChan := make(chan int, 5)
	// Buffered channel basic usage: asynchronously write multiple values to it, then close it to avoid users to wait forever => deadlock
	go func() {
		defer close(bufChan)
		for i := range cap(bufChan) {
			bufChan <- i
		}
	}()
	// Receive multiple data asynch, in the launching goroutine, using for...range over chan
	for i := range bufChan {
		fmt.Println("Recv from bufChan", i)
	}

	// Reuse same channel for bidirectional data sharing. The timing of operations show one sends, one receives, but a goroutine cannot both send and receive, this way.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		ReuseChan(unbufChan, 0)
	}()
	go func() {
		defer wg.Done()
		ReuseChan(unbufChan, 1)
	}()

	wg.Wait()

	// Allocate a new unbuf chan in the same variable, then launch asynch both the producer and the consumer using sync.WaitGroup
	unbufChan = make(chan int)
	wg.Go(func(){
		ProducerUnbufChan(unbufChan)
	})
	wg.Go(func(){
		ConsumerUnbufChan(unbufChan)
	})
	wg.Wait()

	// Allocate new buffered channel in the existing variable. Use range for loops with bufChan capacity and receiver channel
	bufChan = make(chan int, 7)
	wg.Add(2)
	go func() {
		defer wg.Done()
		ProducerBufChan(bufChan)
	}()
	go func() {
		defer wg.Done()
		ConsumerBufChan(bufChan)
	}()
	wg.Wait()

	ProducersConsumerUnbufChan()
	ProducersConsumerBufChan("indexed for loop", false)
	ProducersConsumerBufChan("indefinite for loop + if value,ok + select", false)
	ProducersConsumerBufChan("indefinite for loop + if value,ok", true)
	ProducersConsumerBufChan("for...range", true)
}
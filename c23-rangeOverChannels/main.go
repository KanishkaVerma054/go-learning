package main

// import "fmt"

/*
	Range Over Channels
*/

// func fibonacci(n int, c chan int) {
// 	x, y := 0, 1
// 	for i := 0; i < n; i++ {
// 		c <- x
// 		x, y = y, x+y
// 	}
// 	close(c) // we use close to inform all go routines that the sender has stop sending values.

// 	/*
// 	Key Points about Closing Channels:

// 		1. Sender's Responsibility: Only the sender of a channel should close it. Closing a channel from the receiver's side can lead to panics or unexpected behavior.

// 		2. No More Sends: After a channel is closed, no further values can be sent on it. Attempting to send on a closed channel will cause a panic.

// 		3. Receiving from Closed Channels: Receivers can still receive any values that were sent before the channel was closed and are still in the channel's buffer.

// 		4. Detecting Closure: Receivers can detect if a channel has been closed and all its buffered values have been received by using the two-value form of the receive expression:
// 	*/
// }

// func main() {
// 	c := make(chan int, 10)
// 	go fibonacci(cap(c), c)
// 	for i := range c { // we use range over channel to sequentially receive values from a channel
// 		fmt.Println(i)
// 	}
// }

/*
	selecting on channels using select statement
*/

// example 1

// func fibonacci(c, quit chan int) {
// 	x, y := 0, 1
// 	// this for loop is an infinite loop as it has no condition 
// 	for {
// 		select {
// 		case c <- x:
// 			x, y = y, x+y
// 		case <-quit:
// 			fmt.Println("quit")
// 			return
// 		}
// 	}
// }

// func main() {
// 	c := make(chan int)
// 	quit := make(chan int)
// 	go func()  {
// 		for i := 0; i < 10; i++ {
// 			fmt.Println(<-c)
// 		}
// 		quit <- 0
// 	}()
// 	fibonacci(c, quit)
// }


// Example 2

import (
	"fmt"
	"time"
)

func main() {
	tick := time.Tick(100 * time.Millisecond)
	boom := time.After(500 * time.Millisecond)
	for {
		select {
		case <-tick:
			fmt.Println("tick.")
		case <-boom:
			fmt.Println("BOOM!")
			return
		default:
			fmt.Println("    ,")
			time.Sleep(50 * time.Millisecond)
		}
	}
}
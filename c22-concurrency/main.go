package main

/*
 goroutines
*/

// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	go say("world")
// 	say("hello")
// }

// func say(s string) {
// 	for i := 0; i < 5; i++ { // you can use range 5
// 		time.Sleep(100 + time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

/*
	Channels
*/
// import "fmt"

// func sum(s []int, c chan int) {
// 	sum := 0
// 	for _, v := range s {
// 		sum += v
// 	}
// 	// <- means sending data through a channel
// 	c <- sum // send sum to c
// }

// func main() {
// 	s := []int{7, 2, 8, -9, 4, 0}

// 	c := make(chan int)
// 	go sum(s[:len(s)/2], c)
// 	go sum(s[len(s)/2:], c)
// 	x, y := <-c, <-c // receive from c

// 	fmt.Println(x, y, x+y)
// }

/*
	buffered and unbuffered channels
*/
import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

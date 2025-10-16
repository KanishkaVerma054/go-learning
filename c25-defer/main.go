package main

import "fmt"

/*
	Defer
*/

// Example 1
// func main() {
// 	defer fmt.Println("world")
	
// 	fmt.Println("hello")
// }

// Example 2

func main() {
	fmt.Println("counting")

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}

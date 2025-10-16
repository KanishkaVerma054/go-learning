package main

import "fmt"

func main() {
	fmt.Println(fact(7)) // 42

	var fib func(n int) int

	fib = func(n int) int {
		// base condition for fib function
		if n < 2 {
			return n
		}
		return fib(n-1) + fib (n-2)
	}

	fmt.Println(fib(7)) // 11
}

func fact(n int) int {
	//base condition
	if n == 0 {
		return 1
	}
	return n * fact(n-1)
}
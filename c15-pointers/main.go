package main

import "fmt"

func zeroval(ival int) {
	ival = 0
}

// * is dereferencing operator: used to declare pointer variable and access the value stored in the address.

func zeroptr(iptr *int) { // When used in a parameter declaration (*int), it declares a pointer type.

	// derefrencing a pointer
	*iptr = 0
	fmt.Println("*iptr is",*iptr)
}

func main() {
	i := 1
	fmt.Println("initial:", i)

	zeroval(i)
	fmt.Println("zeroval: ", i)
	
	// pointer
	zeroptr(&i)
	fmt.Println("pointer:", &i) // & operator termed as address operator used to return the address of a variable or to access the address of a variable to a pointer.
}

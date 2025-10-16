package main

import "fmt"

type Vertex struct {
	// X int
	// Y int
	X, Y int
}

// different variation of defining and initializing struct
var(
	v1 = Vertex{1, 2} // has type Vertex
	v2 = Vertex{X: 1} // Y: 0 is implicit
	v3 = Vertex{}	  // X: 0 & Y: 0	
	p = &Vertex{1, 2} // has type *Vertex // it is a pointer to a struct
)

func main() {
	// fmt.Println(Vertex{1, 2})

// accessing the fields of the struct
	// v := Vertex{1,2}
	// v.X = 4 // this will change the initial value of X(which is 1) to 4
	// fmt.Println(v.X)


// pointers and structs
	// v := Vertex{1, 2}
	// p := &v // if we have pointer to a struct we can change the values of a struct
	// p.X = 1e9
	// fmt.Println(v)


// different variation of defining and initializing struct
	fmt.Println(v1, p, v2, v3)
	
	
}

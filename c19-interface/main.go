package main

// import (
// 	"fmt"
// 	"math"
// )

//We use interface to provide some kind of abstract signature that a type can satisfy as long as it has all it has all methods assign to them that interface ask you to implement.
// type Abser interface {
// 	Abs() float64
// }

// func main() {
// 	var a Abser
// 	f := MyFloat(-math.Sqrt2)
// 	v := Vertex{3, 4}

// 	// here a = f because 'a' is of type Abser interface and 'f'(which signify MyFloat method) satisfy the Abser interface signature(.i.e. it must have an Abs() and float64)
// 	a = f

// 	// This works because &v creates a *Vertex pointer, and *Vertex implements Abser
// 	// since the Abs() method has a pointer receiver (func (v *Vertex) Abs() float64)
// 	a = &v


// 	// In the following line, v is a vertex (not *Vertex)
// 	// and does NOT implement Abser.


// 	// Here it will show error because v is of type vertex and the Abs() method is assign to the pointer receiver.
// 	a = v

// 	fmt.Println(a.Abs())
// }

// type MyFloat float64

// func (f MyFloat) Abs() float64 {
// 	if f < 0 {
// 		return float64(-f)
// 	}
// 	return float64(f)
// }

// type Vertex struct {
// 	X, Y float64
// }

// func (v *Vertex) Abs() float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }


// Another Example
// import "fmt"

// type I interface {
// 	M()
// }

// type T struct {
// 	S string
// }

// // This method means type T implements the interface I,
// // but we don't need to explicitly declare that it does so.
// func (t T) M() {
// 	fmt.Println(t.S)
// }

// func main() {

// 	// var i I = T{"hello"} // here var i of interface I is assigned dynamic type T and a dynamic value "hello". Hence it has an concrete implementation before using the i variable,
// 	// i.M() // therefore, here it will not show any error

// 	// zero value of interface type is nil
// 	var i I
// 	i.M() // since it does not have a dynamic type and dynamic value this will show an error that i variable is nil.
// 	// an interface should be implemented correctly when assigned concrete implementation before they are usable.
// }


/*
	Empty Interface
*/

// example1: about empty interface
// import "fmt"

// func main() {
// 	var i interface{}
// 	describe(i)

// 	i = 42
// 	describe(i)

// 	i = "hello"
// 	describe(i)
// }

// func describe(i interface{}) {
// 	fmt.Printf("(%v, %T)\n", i, i)

// example2: assigning value to a empty interface
	//Type asserstion: provides access to an interface value's underlying concrete value. It allows you to check if an interface holds a specific type and, if so, extract that value

	// var i interface{} = "hello" // here the interface{} can be replaced by any
	// var i any = "hello"
	/*
		here the syntax of type assertion:

		t := i.(T)

		where:
		i is the interface variable.
		T is the concrete type you are asserting.
		t is the variable that will hold the underlying value if the assertion is successful
	*/
	
// 	s := i.(string)
// 	fmt.Println(s)

// 	s, ok := i.(string) // in order to check if the type assersion is true. we use the syntax s,ok where ok is a boolean type which tells that is the type assertion is true or not
// 	fmt.Println(s, ok)

// 	f, ok := i.(float64) // this will not throw panic as we have a check whether the type assertion was successful or not. 
// 	fmt.Println(f, ok) // Output => 0, false

// 	// This will be an runtime error.
// 	f = i.(float64) // this will throw panic as we not have a check.
// 	fmt.Println(f) // output => panic: interface conversion: interface {} is string, not float64

// }

/*
	interface in switch statement
*/

// func main() {
// 	do(21)
// 	do("hello")
// 	do(true)
// }

// func do(i interface{}) {
// 	switch v := i.(type) {
// 	case int:
// 		fmt.Printf("Twice %v is %v\n", v, v*2)
// 	case string:
// 		fmt.Printf("%q is %v bytes long\n", v, len(v))
// 	default:
// 		fmt.Printf("I don't know about %T!\n", v)
// 	}
// }


/*
	Stringer interface: refers to the fmt.Stringer interface, which is a fundamental concept for controlling how custom types are represented as strings.

	define by String()
*/

// type Person struct {
// 	Name string
// 	Age int
// }

// func main() {
// 	a := Person{"Arthur Dent", 42}
// 	z := Person{"Zaphod Beeblebrox", 9001}
// 	fmt.Println(a, z)
// }

// // String implements fmt.Stringer for the Point type
// func (p Person) String() string {
// 	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
// }



/*
	Error interface
*/

import (
	"fmt"
	"time"
)

type MyError struct {
	When time.Time
	What string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("at %v, %s",
		e.When,e.What)
}

func run() error {
	return &MyError{
		time.Now(),
		"it didn't work",
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
	}
}
package main

import "fmt"

// struct are for storing values
type Vertex struct {
	Lat, Long float64
}

// Map is a reference type

// Map can also be used to store values. But the biggest use case of map is to find things quickly
// Time Complexity is O(1)
// lookup time, adding time and deleting time is much faster using maps

// var m map[string]Vertex // map syntex: map[type of key(string, int, etc)]Value

// func main() {
// 	m = make(map[string]Vertex)
// 	m["Bell Labs"] = Vertex{
// 		40.68433, -74.39967,
// 	}
// 	fmt.Println(m["Bell Labs"])
// }


// another way to define map

// var m = map[string]Vertex{
// 	"Bell Labs": {
// 		40.68433, -74.39967,
// 	},
// 	"Google": {
// 		37.42202, -122.08408,
// 	},
// }


// func main() {
// 	fmt.Println(m)
// }



/// How to manipulate keys and values of a map?

// There are three ways to declare a map:
// 1. using make; 2. using literal syntax; 3. using var

// if you know the initial values there are only two ways:
// using make; or using literal syntax

// never use var to declare a syntax
// func main() {
// 	// this will throw an error(panic)

// 	// var m map[string]int
// 	// m["key1"] = 9
// 	// fmt.Println(m);

// 	// how to solve this
	
// 	//1. use make
// 	// m := make(map[string]int)
// 	// m["key"] = 9
// 	// fmt.Println(m)

// 	//2. use literal syntax
// 	m := map[string]int{}
// 	m["key1"] = 9
// 	fmt.Println(m)
// }


// Manipulating keys of a map
// func main() {
// 	m := make(map[string]int)

// 	m["Answer"] = 42
// 	fmt.Println("The value: ", m["Answer"])

// 	m["Answer"] = 48
// 	fmt.Println("The value: ", m["Answer"])

// 	delete(m, "Answer")
// 	fmt.Println("The value: ", m["Answer"])


// 	// To differentiate between zero value or absent value

// 	// v, ok: v is to print the value when the key return some value
// 	//ok is a boolean. If ok is true the we will know that the value existed. If false then we ignore the value
// 	v, ok := m["Answer"]
// 	fmt.Println("The value:", v, "Present?", ok)
// }



// Map over slices
// If we want all keys and values of the map

func main() {
	m := make(map[string]int)

	m["Answer"] = 42
	fmt.Println("The value: ", m["Answer"])

	m["Answer"] = 48
	fmt.Println("The value: ", m["Answer"])

	// this is how we loop over maps
	// for key, value := range m {
	// 	fmt.Println(key, value)
	// }

	// if you don't want the key use the '_' identifier value
	for _, value := range m {
		fmt.Println(value)
	}
}


/*
	Q: When to use struct and map

	1. You cannot range over structs but you can range over maps.

	2. You cannot use key of a map to initialize a pointer as it does not have a memory location. Whereas every struct field has a fixed memory location.
	As map internally uses hashes bucket and a lot of internal algorithms to do hash, lookups, add keys remove keys, etc. Due to which they don't have fixed memory alocation. Meomory alocation keeps changing as we add more keys and values.
	When we are iterating over maps the order in which we get the keys are not fixed they are intentionally randamized so that you don't depend on the order.
	To get a fixed order you have to sort it.

	3. We use struct to store data and maps for lookups
*/

// 
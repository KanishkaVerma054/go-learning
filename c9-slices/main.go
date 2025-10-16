package main

import (
    "fmt"
    "slices"
)

func main() {

    var s []string
    fmt.Println("uninit:", s, s == nil, len(s) == 0)
	
	// using make

	// it is predefined predefined function for initializing reference types(channels, slices, map).

	// make function takes 3 arguments:
	// make(type, length, capacity) // type means an array of integer or string
	// e.g: make([]int, 2, 5)
    s = make([]string, 3)
    fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))

    s[0] = "a"
    s[1] = "b"
    s[2] = "c"
    fmt.Println("set:", s)
    fmt.Println("get:", s[2])

    fmt.Println("len:", len(s))

	// append takes two argument
	// append(existing slice, element) // either it takes 1 element or more than 1 element
    s = append(s, "d")
    s = append(s, "e", "f")
    fmt.Println("apd:", s)
	
    c := make([]string, len(s))
    copy(c, s)
    fmt.Println("cpy:", c)

    l := s[2:5]
    fmt.Println("sl1:", l)

    l = s[:5]
    fmt.Println("sl2:", l)

    l = s[2:]
    fmt.Println("sl3:", l)

    t := []string{"g", "h", "i"}
    fmt.Println("dcl:", t)

    t2 := []string{"g", "h", "i"}
    if slices.Equal(t, t2) {
        fmt.Println("t == t2")
    }

    twoD := make([][]int, 3)
    for i := range 3 {
        innerLen := i + 1
        twoD[i] = make([]int, innerLen)
        for j := range innerLen {
            twoD[i][j] = i + j
        }
    }
    fmt.Println("2d: ", twoD)

	// var s []int
	// for i := 0; i < 20; i++ {
	// 	s = append(s, i)
	// 	fmt.Printf("Length: %d, Capacity: %d\n", len(s), cap(s))
	// }

	// if you know the maximum length a slice can have
	// you can use a trick to prevent append function to do the internal calculation(it has to find new memory location, it has to find the backing array with double the capacity) everytime the realocation happens because of the shortage of capacity

	sli := make([]int, 0, 5) 
	printSlice(sli)
	for i := 0; i < 20; i++ {
		sli = append(sli, i)
		printSlice(sli)
	}
}
func printSlice(sli []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(sli), cap(sli), sli)
}
package main

import "fmt"

func main() {

	// will return an array [0 0 0 0 0] as values not defined
	var a [5]int
	fmt.Println("emp:", a)

	// will return an array where in 4th index value will be 100.
	// arr = [0 0 0 0 100]
	a[4] = 100
	fmt.Println("set:", a) // a = [0 0 0 0 100]
	fmt.Println("get:", a[4]) // // arr = 100

	// will return length of the array
	fmt.Println("len:", len(a)) // a = 5

	// will return b = [1 2 3 4 5]
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)
	
	// will return b = [1 2 3 4 5]
	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("idx:", b)

	// will return [[0 1 2] [1 2 3]]
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2D: ", twoD)

	// [[1 2 3] [1 2 3]]
	twoD = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("2D: ", twoD)
}
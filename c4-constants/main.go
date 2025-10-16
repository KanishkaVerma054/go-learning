package main

import (
	"fmt"
	"math"
)

const s string = "constants"

func main() {
	fmt.Println(s)

	const n float64 = 500000000

	const d = 3e20 / n
	fmt.Println(d)

	fmt.Println(int64(d))

	//input for math.Sin() will always in radian

	fmt.Println(math.Sin(n))

	fmt.Println(math.Sin(3*math.Pi/2))
}
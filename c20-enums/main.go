package main

import "fmt"

// Defining a custom type for days of the week
type DayOfWeek int

const (
	Sunday DayOfWeek = iota
	Monday
	Tuesday
	Wednesday
	Thrusday
	Friday
	Saturday
)

func (d DayOfWeek) String() string {
	switch d {
	case Sunday:
		return "Sunday"
	case Monday:
		return "Monday"
	case Tuesday:
		return "Tuesday"
	case Wednesday:
		return "Wednesday"
	case Thrusday:
		return "Thrusday"
	case Friday:
		return "Friday"
	case Saturday:
		return "Saturday"
	default:
		return "Invalid day"
	}
}

func main() {
	// day := Wednesday
	// fmt.Println("Today is", day)

	var today DayOfWeek = Wednesday
	fmt.Println(today)
}
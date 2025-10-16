package main

import (
	"fmt"
	"sync"
	"time"
)

/*
	Mutex
*/

// When Not using mutex

// type Counter struct {
// 	v map[string]int
// }

// func (c *Counter) Inc(key string) {
// 	c.v[key]++
// }

// func (c *Counter) value(key string) int {
// 	return c.v[key]
// }

// func main() {
// 	c := Counter{v: make(map[string]int)}
// 	for i := 0; i < 1000; i++{
// 		go c.Inc("someday")
// 	}

// 	time.Sleep(time.Second)
// 	fmt.Println(c.value("someday"))
// }


/*
	When using mutex

	key concepts: 
	Mutex: Ensures only one goroutine can access shared data at a time
	
	Lock/Unlock: Critical section protection
	
	defer: Ensures the mutex is always unlocked, even if an error occurs
	
	Race condition prevention: Without mutex, concurrent access could lead to data corruption
*/

// SafeCounter is safe to use concurrently
type SafeCounter struct {
	mu sync.Mutex
	v map[string]int
}

// Inc increments the counter for the given key.
func(c *SafeCounter) Inc(key string) {
	c.mu.Lock()

	// Lock so only one goroutines at a time can access the map c.v
	c.v[key]++
	c.mu.Unlock()
}

// Values return the current value of the counter for the given key
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()

	// Lock so only one goroutine at a time can access the map c.v
	defer c.mu.Unlock()
	return c.v[key]
}

func main() {
	c := SafeCounter{v: make(map[string]int)}
	for i := 0; i < 1000; i++ {
		go c.Inc("somekey")
	}

	time.Sleep(time.Second)
	fmt.Println(c.Value("somekey"))
}
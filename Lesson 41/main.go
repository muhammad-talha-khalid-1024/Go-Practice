// working on time

package main

import (
	"fmt"
	"time"
)

func main() {
	// get current time
	currentTime := time.Now()
	fmt.Println("Current time:", currentTime)

	// calculate 2 hours from current time
	addTwoHrs := 2 * time.Hour
	futureTime := currentTime.Add(addTwoHrs)
	fmt.Println("Time 2 hours from current time:", futureTime)

	// measure the execution time of a code block
	start := time.Now()
	a := 1
	for i := 0; i < 10000000; i++ {
		a++
	}
	elapsed := time.Since(start)
	fmt.Println("Loop execution time:", elapsed)
}

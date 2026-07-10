// Go sync.WaitGroup

package main

import (
	"fmt"
	"sync"
	"time"
)

func sayMyName(wg *sync.WaitGroup, name string) {
	defer wg.Done()
	fmt.Println("Name:", name)
}

func runSayMyName() {
	var wg sync.WaitGroup

	wg.Add(2)

	name := "Muhammad Talha Khalid"
	go sayMyName(&wg, name)
	go sayMyName(&wg, name)

	wg.Wait()

	fmt.Println("Both gorountines completed")
}

func printNumber(wg *sync.WaitGroup, number int) {
	defer wg.Done()
	fmt.Println("Printing number:", number)
	time.Sleep(1 * time.Second)
}

func runPrintNumber() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go printNumber(&wg, i)
	}

	wg.Wait()

	fmt.Println("All numbers printed.")
}

func main() {
	runSayMyName()
	runPrintNumber()
}

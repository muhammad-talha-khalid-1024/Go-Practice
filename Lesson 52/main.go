// Go sync.Once

package main

import (
	"fmt"
	"sync"
)

var once sync.Once
var initializing bool

// once is triggered only one time it doesn't matter how much time you triggered it
func initSomething() {
	fmt.Println("Initializing something...")
	initializing = true
}

func doSomething(wg *sync.WaitGroup) {
	// it is in once.Do that's why it is triggering one time
	once.Do(initSomething)
	// if you remove from once.Do then it will triggered same times
	// initSomething()
	fmt.Println("Doing something...")
	wg.Done()
}

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(3)

	for _ = range 3 {
		go doSomething(wg)
	}

	wg.Wait()
}

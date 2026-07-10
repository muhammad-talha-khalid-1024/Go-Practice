// Deadlocks, Live-locks, and Starvation

package main

import (
	"fmt"
	"sync"
	"time"
)

// Deadlocks
var (
	mutex1 sync.Mutex
	mutex2 sync.Mutex
)

func resource1(name string) {
	mutex1.Lock()
	fmt.Println(name, "acquired resource 1")
	resource2(name)
	mutex1.Unlock()
}

func resource2(name string) {
	mutex2.Lock()
	fmt.Println(name, "acquired resource 2")
	resource1(name)
	mutex2.Unlock()
}

// livelocks
var (
	mutexA sync.Mutex
	mutexB sync.Mutex
)

func routineA(name string) {
	mutexA.Lock()
	defer mutexA.Unlock()
	fmt.Println(name, "has mutex A")
	fmt.Println(name, "trying to acquire mutex B...")
	if !mutexB.TryLock() {
		fmt.Println(name, "cannot acquire mutex B. Backing off.")
		// simulate some backoff time
		count := 1000
		for i := 0; i < count; i++ {

		}
		routineA(name)
	} else {
		defer mutexB.Unlock()
		fmt.Println(name, "acquired mutex B")
		fmt.Println(name, "doing some work...")
	}
}

func routineB(name string) {
	mutexB.Lock()
	defer mutexB.Unlock()
	fmt.Println(name, "has mutex B")
	fmt.Println(name, "trying to acquire mutex A...")
	if !mutexA.TryLock() {
		fmt.Println(name, "cannot acquire mutex A. Backing off.")
		// simulate some backoff time
		count := 1000
		for i := 0; i < count; i++ {

		}
		routineB(name)
	} else {
		defer mutexA.Unlock() // recursive call to simulate retry (core of the livelock)
		fmt.Println(name, "acquired mutex A")
		fmt.Println(name, "doing some work...")
	}
}

// Starvation
var (
	mutex   sync.Mutex
	counter int
)

func highPiriority() {
	mutex.Lock()
	time.Sleep(100 * time.Second)
	defer mutex.Unlock()
	counter += 10
}

func lowPiriority() {
	mutex.Lock()
	defer mutex.Unlock()
	counter += 1
}

func main() {
	// Deadlocks
	// go resource1("Goroutine 1")
	// go resource2("Goroutine 2")

	// //  waiting for Deadlocked goroutine
	// fmt.Println("Waiting...")
	// select {}

	// livelocks
	// go routineA("Routine A")
	// go routineB("Routine B")

	// //  wait for routines (although they might not finish due to the livelock)
	// fmt.Println("Waiting...")
	// select {}

	// Starvation
	for i := 0; i < 1000; i++ {
		go highPiriority() // countinuously launch high priority routines
		go lowPiriority()  // start low priority routine first
	}

	// wait for all routines (although low priority migrate starve)
	time.Sleep(1 * time.Second)
	fmt.Println("Final counter value:", counter)
}

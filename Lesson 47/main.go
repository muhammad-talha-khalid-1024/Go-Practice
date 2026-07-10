// Concurrency

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var counter int
	var lock sync.Mutex

	for range 1000 {
		go func() {
			lock.Lock()
			counter++
			lock.Unlock()
		}()
	}

	time.Sleep(15 * time.Second)

	lock.Lock()
	fmt.Println("Expected counter:", 1000)
	fmt.Println("Actual counter:", counter)
	lock.Unlock()
}

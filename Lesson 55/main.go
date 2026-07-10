// Mastering select and for-select | Essential Tools for Concurrency

package main

import (
	"time"
)

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		for i := range 3 {
			ch1 <- i
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		for i := range 3 {
			ch2 <- i
			time.Sleep(1 * time.Second)
		}
	}()

	// for {
	// 	select {
	// 	case value := <-ch1:
	// 		fmt.Println("Received from channel 1:", value)
	// 	case value := <-ch2:
	// 		fmt.Println("Received from channel 2:", value)
	// 	case <-time.After(1 * time.Second):
	// 		fmt.Println("Returning after timeout...")
	// 		return
	// 	}
	// }

	select {}

	// for range 6 {
	// 	select {
	// 	case value := <-ch1:
	// 		fmt.Println("Received from channel 1:", value)
	// 	case value := <-ch2:
	// 		fmt.Println("Received from channel 2:", value)
	// 	}
	// }
}

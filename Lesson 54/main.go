// Channels

package main

import (
	"fmt"
	"sync"
)

func runChannelFun1() {
	intChannel := make(chan int)

	go func() {
		intChannel <- 10
	}()

	readValue, ok := <-intChannel
	fmt.Println(readValue)
	fmt.Println(ok)

	close(intChannel)

	readValue, ok = <-intChannel
	fmt.Println(readValue)
	fmt.Println(ok)
}

func runChannelFun2() {
	intChannel := make(chan int)

	go func() {
		for i := range 5 {
			intChannel <- i
		}
		close(intChannel)
	}()

	for j := range intChannel {
		fmt.Println(j)
	}
}

func runChannelFun3() {
	signal := make(chan any)
	wg := &sync.WaitGroup{}

	for i := range 5 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-signal
			fmt.Println(i, "Started...")
		}(i)
	}
	close(signal)
	wg.Wait()
}

func main() {
	runChannelFun3()
}

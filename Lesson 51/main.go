// Go sync.Cond object

package main

import (
	"fmt"
	"sync"
	"time"
)

var cond = sync.NewCond(&sync.Mutex{})
var integers = make([]int, 1, 10)

func remove(delay time.Duration, i int) {
	time.Sleep(delay)
	fmt.Println(i, "Length before removing:", len(integers))
	integers = integers[1:]
	fmt.Println(i, "Length after removing:", len(integers))
	// cond.Signal()
	cond.Broadcast()
}

func add() {
	for i := 0; i < 5; i++ {
		cond.L.Lock()
		for len(integers) == 2 {
			cond.Wait()
			fmt.Println(i, "Length before adding:", len(integers))
		}
		integers = append(integers, 1)
		fmt.Println(i, "Length after adding:", len(integers))
		go remove(1*time.Second, i)
		cond.L.Unlock()
	}
}

func main() {
	go add()
	time.Sleep(5 * time.Second)
}

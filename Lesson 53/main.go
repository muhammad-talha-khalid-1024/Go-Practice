// Go sync.Pool

package main

import (
	"fmt"
	"sync"
)

type MyStruct struct {
	data string
}

func newMyStructPool(initialCap int) *sync.Pool {
	pool := &sync.Pool{
		New: func() interface{} {
			return &MyStruct{}
		},
	}

	for i := 0; i < initialCap; i++ {
		pool.Put(&MyStruct{})
	}
	return pool
}

func runPoolFun() {
	pool := newMyStructPool(5)
	for i := range 10 {
		item := pool.Get().(*MyStruct)
		item.data = fmt.Sprintf("data %d", i)
		fmt.Println(item.data)
		pool.Put(item)
	}
}

func main() {
	runPoolFun()
}

// Understanding Why a Nil Interface is Different

package main

import "fmt"

func main() {
	var a *int
	var b interface{}

	fmt.Println("a:", a == nil)
	fmt.Println("b:", b == nil)

	b = a

	fmt.Println("a into b:", b == nil)
}

// code Block

package main

import "fmt"

var (
	a = 10
)

func main() {
	fmt.Println("Outer block value of a", a)
	{
		a := 15
		fmt.Println("Inner block value of a", a)
	}
	fmt.Println("Outer block value of a after inner block", a)
}

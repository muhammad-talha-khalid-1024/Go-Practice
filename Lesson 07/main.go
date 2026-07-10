// constants

package main

import "fmt"

// const x = 10
// const y int32 = 15

const (
	x                     = 10
	y               int32 = 15
	applicationName       = "Lession 7"
	isRunning             = false
	character             = 'a'
	isTrue                = 1 < 2
)

func main() {
	var a int
	a = x
	fmt.Println(a)

	var b float64
	b = x
	fmt.Println(b)

	var c int
	c = int(y)
	fmt.Println(c)

	var d int32
	d = y
	fmt.Println(d)

	const z = complex(10.2, 100.9)
	const l = imag(z)
	fmt.Println(z)
	fmt.Println(l)

	fmt.Println(applicationName)
	fmt.Println(isRunning)
	fmt.Println(character)
	fmt.Println(isTrue)
}

func sum(a, b int) int {
	return a + b
}

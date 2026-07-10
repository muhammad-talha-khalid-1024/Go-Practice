// operators And Operands

package main

import (
	"fmt"
	"strconv"
)

func main() {
	var a int32 = 10
	var b int32 = 5

	// Arithmetic Operators
	fmt.Println(a + b)
	fmt.Println(a - b)
	fmt.Println(a * b)
	fmt.Println(a / b)
	fmt.Println(a % b)

	fmt.Println("\n")

	// Bitwise Logical & Shift Operators
	var aa uint8 = 202
	var bb uint8 = 141
	fmt.Println("Value of aa ", aa)
	fmt.Println("Value of bb ", bb)
	fmt.Println("String Conversion of aa ", strconv.FormatUint(uint64(aa), 2))
	fmt.Println("String Conversion of bb ", strconv.FormatUint(uint64(bb), 2))

	c := aa | bb
	fmt.Println("Value of c ", c)
	fmt.Println("String Conversion of OR | " + strconv.FormatUint(uint64(c), 2))

	d := aa & bb
	fmt.Println("Value of d ", d)
	fmt.Println("String Conversion of AND & " + strconv.FormatUint(uint64(d), 2))

	e := aa ^ bb
	fmt.Println("Value of e ", e)
	fmt.Println("String Conversion of XOR ^ " + strconv.FormatUint(uint64(e), 2))

	f := aa &^ bb
	fmt.Println("Value of f ", f)
	fmt.Println("String Conversion of AND NOT &^ " + strconv.FormatUint(uint64(f), 2))

	g := ^aa
	fmt.Println("Value of g ", g)
	fmt.Println("String Conversion of INVERT or NOT ^a " + strconv.FormatUint(uint64(g), 2))

	fmt.Println("\n")

	var aaa uint8 = 20
	fmt.Println("Value of aaa ", aaa)
	result := aaa >> 2
	fmt.Println("String Conversion of Right Shift operation >> " + strconv.FormatUint(uint64(result), 2))

	result2 := aaa << 2
	fmt.Println("String Conversion of Left Shift operation << " + strconv.FormatUint(uint64(result2), 2))

	aaa = 1
	aaa <<= 3
	fmt.Println("String Conversion of bit Mask 3rd bit set to 1 " + strconv.FormatUint(uint64(aaa), 2))

	aaa = 5 | (1 << 1)
	fmt.Println("String Conversion of bit Mask position 1 to 1 " + strconv.FormatUint(uint64(aaa), 2))

	aaa = aaa &^ (1 << 1)
	fmt.Println("String Conversion of 101 clear a bit position 1 " + strconv.FormatUint(uint64(aaa), 2))

	aaa = aaa ^ (1 << 0)
	fmt.Println("String Conversion of 101 clear a bit position 0 " + strconv.FormatUint(uint64(aaa), 2))

	fmt.Println("\n")

	// Comparison Operators
	fmt.Println(a == b)
	fmt.Println(a != b)
	fmt.Println(a < b)
	fmt.Println(a <= b)
	fmt.Println(a > b)
	fmt.Println(a >= b)

	fmt.Println("\n")

	// Logical Operators
	// && , || , !

	// Some other Operators
	// ++ (increment operator)
	// -- (decrement operator)
	// & (address operator)
	// * (de-referencing operator)
	// <- (receive value from channel)
	a++
	fmt.Println(a)
	b--
	fmt.Println(b)
}

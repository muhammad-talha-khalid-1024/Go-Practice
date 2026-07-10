// int data types

package main

import "fmt"

func main() {
	// contains only positive numbers 0 to 255
	var smallPositiveValue uint8
	smallPositiveValue = 10
	fmt.Println(smallPositiveValue)

	// contains positive negative numbers -128 to 127
	var smallNegativeValue int8
	smallNegativeValue = -10
	fmt.Println(smallNegativeValue)

	// contains all numbers
	var myInt int = 2300009
	fmt.Println(myInt)

	// automatically changing into int
	myInt = int(smallPositiveValue)
	fmt.Println(myInt)

	// automatically changing into int
	myInt = int(smallNegativeValue)
	fmt.Println(myInt)

	// give the raw data and alias for uint8
	var myByte byte = 'A'
	fmt.Println(myByte)

	// alias for int32
	var myRune rune = 'B'
	fmt.Println(myRune)
	myRune = '😂'
	fmt.Println(myRune)
	myRune = '😂'
	fmt.Println(myRune)

}

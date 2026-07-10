// float and complex data types

package main

import "fmt"

func main() {
	var smallFloat float32
	fmt.Println(smallFloat)
	smallFloat = 23.07346537
	fmt.Println(smallFloat)

	var bigFloat float64
	fmt.Println(bigFloat)
	bigFloat = 23.073465378477536
	fmt.Println(bigFloat)
	bigFloat = 23.07346537467853475678
	fmt.Println(bigFloat)

	var myComplex complex128
	myComplex = complex(bigFloat, bigFloat)
	fmt.Println(myComplex)

	var myRealPart, myImaginaryPart float64
	myRealPart = real(myComplex)
	myImaginaryPart = imag(myComplex)

	fmt.Println(myRealPart)
	fmt.Println(myImaginaryPart)

}

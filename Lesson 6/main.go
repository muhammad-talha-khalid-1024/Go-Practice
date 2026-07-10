// variables

package main

import "fmt"

var myInt int = 10

var (
	myIntNew int    = 10
	myString string = "Hello world"
)

func main() {
	fmt.Println(myInt)
	something()

	fmt.Println(myIntNew)
	fmt.Println(myString)

	var age = 27
	fmt.Println(age)

	var year, name = 1998, "Muhammad Talha Khalid"
	fmt.Println(year, name)

	ageNew := 28
	yearNew := 2026
	fmt.Println(ageNew, yearNew)

	yearNew, name = 2026, "Muhammad Talha"
	fmt.Println(yearNew, name)

	name = "Talha"
	fmt.Println(name)

	// var apartmentNumber int
	// var apartmentNumber int = 100
	// var apartmentNumber = 100
	// var apartmentNumber, streeName = 100, "968"
	// apartmentNumber := 100
	apartmentNumber, streeName := 100, "968"
	fmt.Println(apartmentNumber, streeName)
}

func something() {
	fmt.Println("Something", myInt)
}

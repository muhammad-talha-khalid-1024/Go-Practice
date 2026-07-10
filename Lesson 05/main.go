// string Data Types

package main

import "fmt"

func main() {
	var myString string
	fmt.Println(myString)
	myString = "Hello world"
	fmt.Println(myString)

	myString = "Hello\nworld"
	fmt.Println(myString)

	myString = `Welcome to the course`
	fmt.Println(myString)

	var fname, lname string
	fname = "Muhamamd Talha"
	lname = "Khalid"

	var fullname string
	fullname = fname + " " + lname
	fmt.Println(fullname)

	fmt.Println("\n")

	fmt.Printf("%s %s\n", fname, lname)

	fmt.Println("\n")

	fullname = fmt.Sprintf("%s %s\n", fname, lname)
	fmt.Println(fullname)
}

// defer Functions

package main

import "fmt"

func main() {
	message := "Hello,"
	greetingFn := func(name string) {
		fmt.Println(message, name)
	}

	// third run this
	defer greetingFn("Muhammad")
	defer greetingFn("Talha")

	// first run this
	fmt.Println("Muhammad Talha Khalid")

	// second run this
	defer func(name string) {
		fmt.Println(message, name)
	}("Muhammad Talha Khalid")

	message = "Hi,"
}

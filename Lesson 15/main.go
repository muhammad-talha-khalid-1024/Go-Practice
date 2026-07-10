// conditional Statements

package main

import "fmt"

func main() {
	age := 10

	if age >= 18 {
		fmt.Println("You are an adult!")
	} else if age >= 13 {
		fmt.Println("You are a teenager!")
	} else if age >= 10 {
		fmt.Println("Your age is 10!")
	} else {
		fmt.Println("Your age is less than 10")
	}

	if isEven(age) == true {
		fmt.Println("Age is even!")
	}

	if even := isEven(age); even == true {
		fmt.Println("Age is even!")
	}
}

func isEven(n int) bool {
	return n&1 == 0
}

// Panic and Recover

package main

import "fmt"

// func function1() {
// 	defer func() {
// 		fmt.Println("function1 deffered function called")
// 	}()
// 	function2()
// }

// func function2() {
// 	defer func() {
// 		fmt.Println("function2 deffered function called")
// 	}()
// 	panic("function2 panicked ")
// }

func panicExample() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic,", r)
		}
	}()
	panic("Something went wrong...")
}

func main() {
	// defer func() {
	// 	fmt.Println("main function deffered function called")
	// }()
	// function1()

	fmt.Println("Start the program")

	panicExample()

	fmt.Printf("Exit the program")
}

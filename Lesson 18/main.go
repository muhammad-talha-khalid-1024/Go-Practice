// break Continue Labels And Goto Statements

package main

import "fmt"

func main() {
	// break statement
	a := 100
	for {
		fmt.Println(a)
		a--

		if a == 90 {
			break
		}
	}

	// continue statement
	for i := 0; i < 5; i++ {
		if i == 2 {
			continue
		}
		fmt.Println(i)
	}

	// labels statement
outerLoop:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				continue outerLoop
			}
			fmt.Printf("i: %d, j: %d\n", i, j)
		}
	}

	// goto statement
	b := 10

	if b == 5 {
		goto end
	}

	if b == 10 {
		goto stop
	}

	fmt.Println(b)
end:
	fmt.Println("The integer 5 is the end of the program.")
stop:
	fmt.Println("The integer 10 is the stop of the program.")
}

// switch Statements

package main

import "fmt"

func main() {
	day := "Monday"

	switch day {
	case "Monday":
		fmt.Println("It's Monday")
	case "Tuesday":
		fmt.Println("It's Tuesday")
	default:
		fmt.Println("It's neither Monday nor Tuesday")
	}

	word := "Test"
	switch wordLength := len(word); wordLength {
	case 3:
		fmt.Printf("Word length of %s is %d.\n", word, wordLength)
	case 4:
		fmt.Printf("Word length of %s is %d.\n", word, wordLength)
	default:
		fmt.Printf("Word length of %s is neither 3 nor 4 but %d.\n", word, wordLength)
	}

	name := "Muhammad Talha Khalid"
	switch nameLength := len(name); {
	case nameLength <= 10:
		fmt.Printf("The length of name %s is less than or equal to 10.\n", name)
	case nameLength <= 20:
		fmt.Printf("The length of name %s is less than or equal to 20.\n", name)
	default:
		fmt.Printf("The length of name %s is greater than 20.\n", name)
	}

	alpha := "a"

	switch alpha {
	case "a":
		fallthrough
	case "b":
		fmt.Println("a or b")
	case "c", "d":
		fmt.Println("c or d")
	default:
		fmt.Println("not a, b, c or d")
	}
}

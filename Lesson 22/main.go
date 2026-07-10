// closure Functions

package main

import "fmt"

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// anonymous function and callback functions
func sliceOperations(s []int, op func(int) int) []int {
	result := make([]int, len(s))
	for index, value := range s {
		result[index] = op(value)
	}
	return result
}

func main() {
	increament := counter()
	fmt.Println(increament())
	fmt.Println(increament())
	fmt.Println(increament())

	numbers := []int{1, 2, 3, 4, 5}

	squared := sliceOperations(numbers, func(i int) int {
		return i * i
	})

	fmt.Println(squared, "of", numbers)
}

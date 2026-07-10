// functions Variadic Parameters

package main

import "fmt"

func main() {
	sayHi()
	fname := fullname("Muhammad Talha", "Khalid")
	sayHiToSomeOne(fname)
	fn, len := fullnameWithLength("Muhammad Talha", "Khalid")
	fmt.Printf("My name is %s which is helding %d characters.\n", fn, len)

	// variadic paramters
	nums := []int{1, 2, 3, 4, 5}
	totalSum := sumOfNumber(nums...)
	fmt.Println(totalSum)
}

func sayHi() {
	fmt.Println("Hi!")
}

func sayHiToSomeOne(name string) {
	fmt.Printf("Hi %s\n", name)
}

func fullname(fname string, lname string) string {
	return fmt.Sprintf("%s %s", fname, lname)
}

func fullnameWithLength(fname string, lname string) (string, int) {
	name := fmt.Sprintf("%s %s", fname, lname)
	length := len(name)
	return name, length
}

// variadic paramters
func sumOfNumber(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

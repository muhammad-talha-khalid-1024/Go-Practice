// call By Values

package main

import "fmt"

func main() {
	s := []int{1, 2}

	fmt.Println("Slice:", s)
	fmt.Println("Slice length:", len(s))

	somethingSlice(s)

	fmt.Println("Slice after updating:", s)
	fmt.Println("Slice length after updating:", len(s))

	myMap := map[int]string{
		0: "Muhammad Talha",
		1: "Khalid",
	}

	fmt.Println("Map:", myMap)

	somethingMap(myMap)

	fmt.Println("Map after deleting:", myMap)
}

func somethingSlice(s []int) {
	s[0] = 100
	s = append(s, 1000)
	fmt.Println("Slice length when updating:", len(s))
}

func somethingMap(mMap map[int]string) {
	delete(mMap, 0)
}

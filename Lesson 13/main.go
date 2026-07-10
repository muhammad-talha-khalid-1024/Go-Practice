// maps

package main

import "fmt"

func main() {
	// Nil map
	var nameAge map[string]int
	fmt.Println("value of a nil map ", nameAge["foo"])

	// if map didn't decleared it give us the error
	// nameAge["foo"] = 30
	// fmt.Println(nameAge)

	// variable decleared
	nameAge = map[string]int{
		"a": 10,
		"b": 2,
		"c": 1998,
		"d": 2003,
	}

	nameAge["foo"] = 24
	nameAge["bar"] = 19
	nameAge["fooBar"] = 45
	fmt.Println("length of a map after declearing ", len(nameAge))

	// reading map
	fmt.Println("value of a decleared map with indexing ", nameAge["d"])

	// changing value
	nameAge["c"] = 2000
	fmt.Println("change value of a decleared map with indexing ", nameAge["c"])

	// Empty map
	nameAge2 := map[string]int{}
	fmt.Println("length of a empty map ", len(nameAge2))

	// Nil map with make
	nameAge3 := make(map[string]int)
	fmt.Println("length of a nil map with make ", len(nameAge3))

	// comma ok idiom
	nameGrade := map[string]int{
		"a": 78,
		"b": 88,
		"c": 98,
		"d": 50,
	}

	gradeD, ok := nameGrade["d"]
	fmt.Println("fetching and checking the value: GradeD ", gradeD, " OK ", ok)
	gradeE, ok := nameGrade["e"]
	fmt.Println("fetching and checking the value: GradeE ", gradeE, " OK ", ok)

	a := map[string][]int{
		"foo": {1, 2, 3, 4},
	}
	fmt.Println(a)
	fmt.Println(a["foo"])
	fmt.Println(a["foo"][0])
}

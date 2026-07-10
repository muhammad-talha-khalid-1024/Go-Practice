// pointers

package main

import (
	"errors"
	"fmt"
)

type student struct {
	fname    string
	lname    string
	classes  []string
	guardian string
	age      int
	height   int
	weight   int
}

func main() {
	var agePtr *int

	age := 10
	agePtr = &age
	ageValue := *agePtr
	fmt.Println("Age", age)
	fmt.Println("Pointer of age", agePtr)
	fmt.Println("Pointer of age value", ageValue)

	name := "Muhammad Talha Khalid"
	namePtr := &name
	nameValue := *namePtr
	fmt.Println("Name", name)
	fmt.Println("Pointer of name", namePtr)
	fmt.Println("Pointer of name value", nameValue)

	a := 10

	// normally it will return 10
	increment(a)
	fmt.Println("Without pointer:", a)

	// but if we use pointer instead
	increment2(&a)
	fmt.Println("With pointer:", a)

	std := student{
		fname: "Muhamamd Talha",
		lname: "Khalid",
	}

	previousLastName, err := updateLastName(&std, "")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(previousLastName)

	prettyPrintStudentName(&std)
}

func increment(x int) {
	x++
}

func increment2(x *int) {
	*x++
}

func updateLastName(std *student, newLastName string) (*string, error) {
	if newLastName == "" {
		return nil, errors.New("empty new last name")
	}
	previousLastName := std.lname
	std.lname = newLastName
	return &previousLastName, nil
}

func prettyPrintStudentName(std *student) {
	fmt.Printf("First Name: %s\nLast Name: %s\n", std.fname, std.lname)
}

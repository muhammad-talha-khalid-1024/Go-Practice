// struct

package main

import "fmt"

func main() {
	type student struct {
		fname    string
		lname    string
		age      int
		subjects []string
	}

	// create a struct
	var std student
	fmt.Print("Create a struct ")
	fmt.Printf("%+v\n", std)

	// intialize a struct
	std = student{
		"Muhammad Talha",
		"Khalid",
		27,
		[]string{"Web programming", "DBMS"},
	}
	fmt.Print("Update a struct ")
	fmt.Printf("%+v\n", std)

	// intialize a struct without complete data
	std2 := student{
		fname: "Zaid",
		lname: "Mansoor",
		age:   28,
	}
	fmt.Print("new struct ")
	fmt.Printf("%+v\n", std2)

	fmt.Println("Full name of student 1:", std.fname, std.lname)
	fmt.Println("Full name of student 2:", std2.fname, std2.lname)

	std2.subjects = append(std2.subjects, "Web programming")
	fmt.Print("update struct ")
	fmt.Printf("%+v\n", std2)

	// anonymous struct
	guardian := struct {
		fname string
		lname string
	}{
		fname: "Muhammad Talha",
		lname: "Khalid",
	}
	fmt.Print("anonymous struct ")
	fmt.Printf("%+v\n", guardian)
}

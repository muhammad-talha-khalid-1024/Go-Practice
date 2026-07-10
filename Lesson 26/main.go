// types And Methods And Method Expressions

package main

import "fmt"

// these are types
type Person struct {
	name string
	age  int
}

type Circle struct {
	radius float64
}

type Rectangle struct {
	length float64
	width  float64
}

type Calculator struct{}

type Printer struct{}

// these are methods
func (p Person) getDetails() string {
	return fmt.Sprintf("Name: %s\nAge: %d\n", p.name, p.age)
}

func (c Circle) Area() float64 {
	return 3.14 * c.radius * c.radius
}

func (r *Rectangle) recArea() float64 {
	return r.length * r.width
}

func (r *Rectangle) setRectangleLength(l float64) {
	r.length = l
}

func updateLength(r *Rectangle, l float64) {
	r.setRectangleLength(l)
}

func (c *Calculator) Add(a, b int) int {
	return a + b
}

func AddFunction(a, b int) int {
	return a + b
}

func ArthimeticOperation(f func(int, int) int, a, b int) int {
	return f(a, b)
}

func (p *Printer) Print(m string) {
	fmt.Println("Printer value:", m)
}

func main() {
	rec := Rectangle{length: 5.0, width: 3.0}
	fmt.Println("Area of Rectangle:", rec.recArea())

	// rec.setRectangleLength(10)
	updateLength(&rec, 25)
	fmt.Println("Area of Rectangle after updating length:", rec.recArea())

	addition := ArthimeticOperation(AddFunction, 2, 5)
	fmt.Println("Addition:", addition)

	cal := Calculator{}
	addition2 := ArthimeticOperation(cal.Add, 10, 15)
	fmt.Println("Addition 2:", addition2)

	printer := &Printer{}
	printFunc := printer.Print
	printFunc("Hello world")

	// method expressions
	f1 := Person.getDetails
	p := Person{name: "Muhammad Talha", age: 27}
	fmt.Println(f1(p))

	// Method expression for the SetLength method of Rectangle
	f2 := (*Rectangle).setRectangleLength

	// Creating an instance of Rectangle
	r := &Rectangle{length: 5, width: 3}

	// Calling the method expression as a function
	f2(r, 1)

	// Checking if SetLength modified the Rectangle
	fmt.Println(r.length) // Output:
}

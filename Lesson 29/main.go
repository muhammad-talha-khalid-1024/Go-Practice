// interfaces

package main

import "fmt"

type Shape interface {
	Area() float64
}

type Object interface {
	Name() string
	Shape
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.148 * c.Radius * c.Radius
}

type Square struct {
	Width float64
}

func (s Square) Area() float64 {
	return s.Width * s.Width
}

func printShape(s Shape) {
	fmt.Printf("Area: %f\n", s.Area())
}

func (r Rectangle) Name() string {
	return "Rectangle"
}

func printObject(o Object) {
	fmt.Printf("Area: %f\nName: %s", o.Area(), o.Name())
}

func main() {
	rectangle := Rectangle{Width: 4.5, Height: 3.8}
	circle := Circle{Radius: 6.2}
	square := Square{Width: 7}

	shapes := []Shape{rectangle, circle, square}

	for _, shape := range shapes {
		printShape(shape)
	}

	printObject(rectangle)
}

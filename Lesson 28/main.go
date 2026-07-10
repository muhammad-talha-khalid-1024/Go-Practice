// embedding Composition And Promotion

package main

import "fmt"

type Engine struct {
	HorsePower int
}

// start engine
func (e *Engine) Start() {
	fmt.Println("Engine Started!")
}

type GPS struct {
	Model string
}

type Car struct {
	Make  string
	Model string
	Year  int
	Engine
	GPS
}

// drive a car
func (c *Car) Drive() {
	fmt.Printf("Driving my %s %s %d...\n", c.Make, c.Model, c.Year)
}

func main() {
	myCar := Car{
		Make:  "Ford",
		Model: "Focus",
		Year:  2017,
		Engine: Engine{
			HorsePower: 200,
		},
		GPS: GPS{Model: "Focus EcoBoost"},
	}

	fmt.Printf("Car Make: %s\nCar Model: %s\nCar Year: %d\nCar Engine: %d\nCar GPS: %s\n", myCar.Make, myCar.Model, myCar.Year, myCar.HorsePower, myCar.GPS.Model)

	myCar.Start()
	myCar.Drive()
}

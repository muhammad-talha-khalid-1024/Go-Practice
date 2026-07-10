// Custom JSON Marshalling and Unmarshalling

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type CarType int

const (
	_ CarType = iota
	Hatchback
	Sedan
	SUV
)

var (
	stringToCarType = map[string]CarType{
		"hatchback": Hatchback,
		"sedan":     Sedan,
		"suv":       SUV,
	}

	carTypeToString = map[CarType]string{
		Hatchback: "hatchback",
		Sedan:     "sedan",
		SUV:       "suv",
	}
)

func (c CarType) String() string {
	return carTypeToString[c]
}

func (c CarType) MarshalJSON() ([]byte, error) {
	t, ok := carTypeToString[c]
	if !ok {
		return nil, errors.New("Invalid car type provided.")
	}
	return []byte(`"` + t + `"`), nil
}

func (c *CarType) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	t, ok := stringToCarType[s]
	if !ok {
		return fmt.Errorf("Invalid car type %s", s)
	}
	*c = t
	return nil
}

func carType() {
	c := Hatchback
	b, err := json.Marshal(c)
	if err != nil {
		fmt.Println("Error marshalling car type", err)
		panic(err)
		os.Exit(1)
	}
	fmt.Println(string(b))

	var unmarshalCarType CarType
	err = json.Unmarshal([]byte(`"suv"`), &unmarshalCarType)
	if err != nil {
		fmt.Println("Error unmarshalling car type", err)
		panic(err)
		os.Exit(1)
	}
	fmt.Println(unmarshalCarType)
}

func main() {
	carType()
	color()
}

type Color string

const (
	Green  Color = "green"
	Orange Color = "orange"
	Yellow Color = "yellow"
)

var validColors = map[Color]struct{}{
	Green:  {},
	Orange: {},
	Yellow: {},
}

func (c Color) String() string {
	return string(c)
}

func (c Color) ColorMarshalJSON() ([]byte, error) {
	_, ok := validColors[c]
	if !ok {
		return nil, fmt.Errorf("Invalid color %s", c)
	}
	return []byte(`""` + c + `""`), nil
}

func (c *Color) ColorUnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("failed to unmarshal %w", err)
	}

	_, ok := validColors[Color(s)]
	if !ok {
		return fmt.Errorf("Invalid color %s", s)
	}

	*c = Color(s)
	return nil
}

func color() {
	c := Green
	b, err := json.Marshal(c)
	if err != nil {
		fmt.Println("Error marshalling color", err)
		panic(err)
	}
	fmt.Println(string(b))

	var unmarshalColor Color
	err = json.Unmarshal([]byte(`"yellow"`), &unmarshalColor)
	if err != nil {
		fmt.Println("Error unmarshalling color", err)
		panic(err)
	}
	fmt.Println(unmarshalColor)
}

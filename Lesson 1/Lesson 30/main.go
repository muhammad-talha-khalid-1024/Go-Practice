// Type Assertions, and Type Switch

package main

import "fmt"

func checkType(value interface{}) {
	switch value := value.(type) {
	case int:
		fmt.Println("Type is an int:", value)
	case string:
		fmt.Println("Type is a string:", value)
	case float64:
		fmt.Println("Type is an float64:", value)
	default:
		fmt.Println("Unknown type:", value)
	}
}

func main() {
	// Type Assertions
	var emptyInterface any
	emptyInterface = "Hello world"

	if str, ok := emptyInterface.(string); ok {
		fmt.Println("The underlying value is a string:", str)
	} else {
		fmt.Println("Unknown type")
	}

	// Type Switch
	checkType(20)
	checkType("Muhammad Talha")
	checkType(3.14)
	checkType(true)
}

// Error Handling, Sentinel Errors and Error Wrapping/Unwrapping

package main

import (
	"errors"
	"fmt"
)

// error handling
// type CustomError struct {
// 	Code    int
// 	Message string
// }

// func (cusErr CustomError) Error() string {
// 	return fmt.Sprintf("Error %d: %s", cusErr.Code, cusErr.Message)
// }

// func Divide(a, b float64) (float64, error) {
// 	if b == 0 {
// 		// return 0, errors.New("Cannot divide by zero")
// 		// return 0, fmt.Errorf("Cannot divide by zero: %f", b)
// 		return 0, CustomError{Code: 1, Message: "Cannot divide by zero"}
// 	}
// 	return a / b, nil
// }

// // Wrapping/Unwrapping errors
// func firstFunction() error {
// 	return fmt.Errorf("Original Error: Something went wrong in first function")
// }

// func secondFunction() error {
// 	firstErr := firstFunction()
// 	if firstErr != nil {
// 		return fmt.Errorf("Failed in second function: %w", firstErr)

// 		// join error
// 		// secondErr := errors.New("Failed in second function")
// 		// return errors.Join(firstErr, secondErr)
// 	}
// 	return nil
// }

type CustomErrorWrapUnwrap struct {
	Message string
	Wrapped error
}

func (e CustomErrorWrapUnwrap) Error() string {
	return fmt.Sprintf("%s: %v", e.Message, e.Wrapped)
}

func (e CustomErrorWrapUnwrap) Unwrap() error {
	return e.Wrapped
}

func SomeFunction() error {
	return CustomErrorWrapUnwrap{
		Message: "Original Error: Something went wrong",
		Wrapped: errors.New("Wrapped error"),
	}
}

func main() {
	// result, err := Divide(55, 4)
	// if err != nil {
	// 	fmt.Println("error:", err)
	// 	return
	// }
	// fmt.Println("result:", result)

	// // Wrap error
	// secondFunc := secondFunction()
	// fmt.Println(secondFunc)

	// // Unwrap error
	// innerError := errors.Unwrap(secondFunc)
	// fmt.Println("Inner Error:", innerError)

	someErr := SomeFunction()
	fmt.Println("Error:", someErr)

	someErr = errors.Unwrap(someErr)

	innerSomeError := fmt.Errorf("innermost: %w", someErr)
	fmt.Println("Innermost Error: ", innerSomeError)
}

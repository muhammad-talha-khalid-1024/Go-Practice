// Compare Errors Using errors.Is & errors.As

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// var customError = CustomError{Message: "First error"}

type CustomError struct {
	Message string
	Status  int
}

func (c CustomError) Error() string {
	return c.Message
}

func errorFunction() error {
	// return fmt.Errorf("some function error: %w", customError)
	return CustomError{Message: "Original Error: Something went wrong", Status: 400}
}

func main() {
	// Sentinal error
	// err := errorFunction()
	// if err != nil {
	// 	if errors.Is(err, customError) {
	// 		fmt.Println("Sentinal Error")
	// 	}
	// }

	// errors.Is, use for error instance
	if _, err := os.Open("non-existing"); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("File doesn't exists:", fs.ErrNotExist)
		} else {
			fmt.Println(err)
		}
	}

	// errors.As, used for error type
	err := errorFunction()

	var customError CustomError
	if errors.As(err, &customError) {
		fmt.Println("Extracted Custom Error:", customError.Message)
		fmt.Println("Error Code:", customError.Status)
	}

	if _, err := os.Open("non-existing"); err != nil {
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			fmt.Println("Failed at path:", pathErr.Op)
		}
	}
}

package main

import (
	"errors"
	"fmt"
)

// ErrorDivisionByZero is a custom error message
var ErrorDivisionByZero = errors.New("cannot divide by zero")
var ErrNotFound = errors.New("task with id not found")

// return error from func
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrorDivisionByZero
	}

	return a / b, nil
}

// formatted error
func getTask(id int64) error {
	return fmt.Errorf("task with ID %d not found", id)
}

func main() {
	res, err := divide(92, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println(res)

	err = getTask(10)

	if errors.Is(err, ErrNotFound) {
		fmt.Println("The task was not found")
	}

	// execute before closing the main func
	defer fmt.Println("First")
	defer fmt.Println("Second")
	defer fmt.Println("Third")
}

package main

import "fmt"

func main() {
	status := "completed"

	// switch with expression
	switch status {
	case "pending":
		fmt.Println("Task is waiting")

	case "in_progress":
		fmt.Println("Task is being worked on")

	case "completed":
		fmt.Println("Task is finished")

	default:
		fmt.Println("Unknown task status")
	}

	// switch without expression
	marks := 85

	switch {
	case marks >= 90:
		fmt.Println("Grade A")

	case marks >= 80:
		fmt.Println("Grade B")

	case marks >= 70:
		fmt.Println("Grade C")

	default:
		fmt.Println("Fail")
	}
}

package main

import "fmt"

func main() {
	// untyped constant
	const userName = "Marry Jane"

	// typed constant
	const userAge int = 64

	// multiple constant declaration
	const (
		StatusPending   = "pending"
		StatusCompleted = "completed"
		StatusCancelled = "cancelled"
	)

	// iota (generate consecutive integer values insdide a constant declaration block)
	const (
		Sunday = iota
		Monday
		Tuesday
		Wednesday
		Thursday
		Friday
		Saturday
	)

	fmt.Println(Sunday)   // 0
	fmt.Println(Monday)   // 1
	fmt.Println(Tuesday)  // 2
	fmt.Println(Saturday) // 6

}

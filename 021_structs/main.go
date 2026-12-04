package main

import "fmt"

func main() {
	// declare a struct
	type Task struct {
		ID          int
		Title       string
		Description string
		Status      string
	}

	// create struct instance
	var task1 Task

	// field by field initialization
	task1.ID = 001
	task1.Title = "First task"
	task1.Description = "Description for the first task"
	task1.Status = "completed"

	// struct literal
	task2 := Task{
		ID:          002,
		Title:       "Second task",
		Description: "Description for the second task",
		Status:      "pending",
	}

	// positioned initialization
	task3 := Task{003, "Third task", "Description for the third task", "pending"}

	fmt.Println(task1)
	fmt.Println(task2)
	fmt.Println(task3)

	// modifying struct
	task2.Status = "completed"

	// accessing struct value
	fmt.Println("Task 2 status:", task2.Status)

}

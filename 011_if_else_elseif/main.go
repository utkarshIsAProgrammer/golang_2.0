package main

import "fmt"

func main() {
	marks := 85

	// if else elseif
	if marks >= 90 {
		fmt.Println("Grade A")
	} else if marks >= 80 {
		fmt.Println("Grade B")
	} else if marks >= 70 {
		fmt.Println("Grade C")
	} else if marks >= 60 {
		fmt.Println("Grade D")
	} else {
		fmt.Println("Fail")
	}

	// if statement with initialization
	if age := 20; age >= 18 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Minor")
	}
}

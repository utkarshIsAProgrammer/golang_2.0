package main

import "fmt"

func main() {
	number := 10

	number++
	fmt.Println(number) // 11

	number--
	fmt.Println(number) // 10

	// NOTE: Expressions are not allowed result = number++ (INVALID)
}

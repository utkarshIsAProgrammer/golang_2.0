package main

import "fmt"

func main() {
	// creating a pointer
	age := 20
	var agePointer *int = &age
	fmt.Println(agePointer)

	// manipulating using pointer
	*agePointer = 21
	fmt.Println(age)

	fmt.Println(&age)
	fmt.Println(&agePointer)

	/*
		NOTE: * is the dereferencing operator (get value from the address)
		NOTE: & is the address-of operator (get address from the value)
	*/

}

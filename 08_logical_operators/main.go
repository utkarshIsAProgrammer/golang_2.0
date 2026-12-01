package main

import "fmt"

func main() {
	// AND
	age := 20
	hasLicense := true
	fmt.Println(age >= 18 && hasLicense) // true

	// OR
	isAdmin := false
	isModerator := true
	fmt.Println(isAdmin || isModerator) // true

	// NOT
	isLoggedIn := false
	fmt.Println(!isLoggedIn) // true

}

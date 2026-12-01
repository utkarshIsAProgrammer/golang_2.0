package main

import "fmt"

func main() {
	// explicit typed variable
	var user1 string = "User1"
	fmt.Println(user1)

	// type inference variable
	var user2 = "User2"
	fmt.Println(user2)

	// short variable declaration
	user3 := "User3"
	fmt.Println(user3)

	// multiple variable declaration
	var (
		user4 = "User4"
		user5 = "User5"
		user6 = "User6"
	)
	fmt.Println(user4)
	fmt.Println(user5)
	fmt.Println(user6)

	// assignment in one line
	var male, female = 7, 9
	fmt.Println(male, female)

}

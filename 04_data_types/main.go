package main

import "fmt"

func main() {
	// integer
	var canBeNegative int = -21
	var nonNegative uint = 49
	fmt.Println(canBeNegative, nonNegative)

	// float
	var price float32 = 33.29
	fmt.Println(price)

	// string
	var name string = "indiedev"
	var domain string = "codes"

	// string concatenation
	fmt.Println(name + " " + domain)

	// boolean
	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)

	// byte (represent 8 bits of value)
	var letter = "A"
	fmt.Println(letter)

	// rune (shows unicode point)
	var character rune = '世'
	fmt.Println(character)

	// complex number
	var complexNumber complex64 = 5 + 9i
	fmt.Println(complexNumber)

}

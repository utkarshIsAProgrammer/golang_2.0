package main

import "fmt"

func main() {
	// basic for loop
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// conditioned while loop
	i := 1
	for i <= 5 {
		fmt.Println(i)
		i++
	}

	// infinite loop
	/* for {
		fmt.Println("Running...")
		break
	} */

	// loop without initialization
	for ; i <= 5; i++ {
		fmt.Println(i)
	}

	// break statement
	for i := 1; i <= 10; i++ {
		if i == 5 {
			break
		}

		fmt.Println(i)
	}

	// continue statement
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue
		}

		fmt.Println(i)
	}

	// ranged for loop
	name := "indiedev"

	for index, character := range name {
		fmt.Printf("%d %c\n", index, character)
	}
}

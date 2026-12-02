package main

import "fmt"

func main() {
	// using slice literal
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println(numbers)

	// using make function
	makeNumbers := make([]int, 3, 8) // 3 is length and 8 is capacity
	fmt.Println("Length:", len(makeNumbers))
	fmt.Println("Capacity:", cap(makeNumbers))

	// nil slice
	var nilSlice []int
	fmt.Println(nilSlice)

	// append to nilSlice
	nilSlice = append(nilSlice, 20, 10, 30, 50, 40)
	fmt.Println(nilSlice)

	// appending slice to the slice using ellipsis operator
	makeNumbers = append(makeNumbers, nilSlice...)
	fmt.Println(makeNumbers)

	// slicing a slice
	slicedSlice := makeNumbers[3:6]
	fmt.Println(slicedSlice)

	// slice share underlying array
	ogSlice := []string{"A", "B", "C", "D", "E", "F"}
	fakeSlice := ogSlice[1:5]
	fakeSlice[0] = "b"

	fmt.Println("OG:", ogSlice)
	fmt.Println("Copy", fakeSlice)

	// copy array
	copied := make([]string, len(ogSlice))
	copy(copied, ogSlice)
	copied[0] = "a"

	fmt.Println("OG:", ogSlice)
	fmt.Println("Copy:", copied)
}

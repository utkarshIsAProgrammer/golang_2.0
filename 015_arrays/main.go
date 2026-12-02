package main

import "fmt"

func main() {
	// declaration
	var numbers [4]int
	fmt.Println(numbers)

	// declaration and initialization
	filledNumbers := [5]int{1, 2, 3, 4, 5}
	fmt.Println(filledNumbers)

	// ellipsis operator for inferred array length
	// golang itself determines the size of array from the number of elements
	manyNumbers := [...]int{9, 8, 7, 6, 5, 4, 3, 2, 1}
	fmt.Println(manyNumbers)

	// array indexing
	fmt.Println(manyNumbers[5]) // 4
	fmt.Println(manyNumbers[1]) // 8

	// change an element
	manyNumbers[0] = 10
	fmt.Println(manyNumbers[0]) // 10

	// array length
	fmt.Println(len(numbers)) // 4

	// arrays are values therefore: (copied array is independent)
	copiedNumbers := numbers
	copiedNumbers[0] = 49
	copiedNumbers[1] = 29
	copiedNumbers[2] = 89
	copiedNumbers[3] = 47
	fmt.Println(copiedNumbers)

	// multidimensional arrays (2D)
	matrix := [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(matrix)
}

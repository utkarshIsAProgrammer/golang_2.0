package main

import "fmt"

func main() {
	// map literal
	marks := map[string]int{
		"Alice":   90,
		"Bob":     85,
		"Charlie": 95,
	}
	fmt.Println(marks)

	// using make
	makeMarks := make(map[string]int)

	// add element to the map
	makeMarks["DSA"] = 99
	makeMarks["System Design"] = 89
	makeMarks["Backend"] = 99

	fmt.Println(makeMarks)
	fmt.Println(len(makeMarks))

	// nil map
	var nilMarks map[string]int
	fmt.Println(nilMarks)
	fmt.Println(len(nilMarks))
	fmt.Println(nilMarks == nil)

	// update existing value
	makeMarks["DSA"] = 92
	fmt.Println("DSA:", makeMarks["DSA"])

	// checking whether key exists
	value, ok := makeMarks["System Design"]
	fmt.Println("System Design:", value)
	fmt.Println(ok)

	// delete element
	delete(marks, "Alice")
	fmt.Println(marks)

	// iteration over map
	for key, value := range marks {
		fmt.Println(key, value)
	}

	// maps are references
	og := map[string]bool{
		"isProgrammer": true,
		"isAdmin":      true,
		"isDesigner":   false,
	}

	copied := og
	copied["isAdmin"] = false

	fmt.Println("OG:", og)
	fmt.Println("Copied:", copied)
}

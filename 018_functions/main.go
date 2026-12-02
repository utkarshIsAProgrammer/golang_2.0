package main

import "fmt"

// func with parameter
func greet(name string) {
	fmt.Printf("Hello %s!\n", name)
}

// func with multiple parameter of same type and a return type
func add(a, b int) int {
	return a + b
}

// func with multiple return values
func divide(a, b float64) (float64, string) {
	if b == 0 {
		return 0, "Cannot divide by 0"
	}

	return a / b, "Divide successfully"
}

// func with named return value
func subtract(a, b int) (result int) {
	result = a - b
	return result
}

// variadic function
func sum(numbers ...int) int {
	total := 0

	for _, num := range numbers {
		total += num
	}

	return total
}

// closure func
func counter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}

func main() {
	greet("Indiedev")
	greet("Panchajanya")

	addResult := add(5, 7)
	fmt.Println("Add:", addResult)

	divideResult, msg := divide(92, 4)
	fmt.Println("Divide:", divideResult, msg)

	subtractResult := subtract(97, 87)
	fmt.Println("Subtract:", subtractResult)

	sumResult := sum(10, 20, 30, 40, 50)
	fmt.Println("Sum:", sumResult)

	// func as value
	operation := add
	valueAdd := operation(10, 20)
	fmt.Println("Func as value:", valueAdd)

	// anonymous func
	func() {
		fmt.Println("Anonymous function...")
	}()

	next := counter()

	fmt.Println(next())
	fmt.Println(next())
	fmt.Println(next())
	fmt.Println(next())
	fmt.Println(next())

}

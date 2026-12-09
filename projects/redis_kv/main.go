package main

import (
	"fmt"
)

func main() {
	s := NewStore()
	s.Set("a", "42")
	s.Set("b", "29")
	s.Set("c", "18")

	value, exists := s.Get("a")
	fmt.Println(value, exists)

	fmt.Println("Redis made in Go, by indiedev!")
}
